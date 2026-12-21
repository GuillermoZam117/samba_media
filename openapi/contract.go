// Package openapi embeds the published OpenAPI v1 contract and implements
// validation plus backwards-compatibility checks used by CI and contract tests.
package openapi

import (
	"context"
	"embed"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

//go:embed v1.yaml v1.baseline.yaml
var files embed.FS

// SpecYAML is the current published OpenAPI v1 contract.
var SpecYAML = mustRead("v1.yaml")

// BaselineYAML is the compatibility baseline for the current sprint.
var BaselineYAML = mustRead("v1.baseline.yaml")

func mustRead(name string) []byte {
	raw, err := files.ReadFile(name)
	if err != nil {
		panic(fmt.Sprintf("openapi: read embedded %s: %v", name, err))
	}
	return raw
}

// Parse loads and validates an OpenAPI document from YAML/JSON bytes. External
// references are disabled so validation is deterministic and offline.
func Parse(data []byte) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false
	doc, err := loader.LoadFromData(data)
	if err != nil {
		return nil, fmt.Errorf("openapi: load: %w", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("openapi: validate: %w", err)
	}
	return doc, nil
}

// Load parses and validates the embedded current contract.
func Load() (*openapi3.T, error) { return Parse(SpecYAML) }

// LoadBaseline parses and validates the embedded compatibility baseline.
func LoadBaseline() (*openapi3.T, error) { return Parse(BaselineYAML) }

// ValidateExamples checks every explicit example in the document against its
// schema. It returns human-readable errors (empty when all examples are valid).
func ValidateExamples(doc *openapi3.T) []string {
	var problems []string
	validateMediaType := func(where string, mt *openapi3.MediaType) {
		if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
			return
		}
		if mt.Example != nil {
			if err := mt.Schema.Value.VisitJSON(mt.Example, openapi3.MultiErrors()); err != nil {
				problems = append(problems, fmt.Sprintf("%s example: %v", where, err))
			}
		}
		for name, ex := range mt.Examples {
			if ex == nil || ex.Value == nil || ex.Value.Value == nil {
				continue
			}
			if err := mt.Schema.Value.VisitJSON(ex.Value.Value, openapi3.MultiErrors()); err != nil {
				problems = append(problems, fmt.Sprintf("%s example %q: %v", where, name, err))
			}
		}
	}

	if doc.Components != nil {
		names := sortedKeys(doc.Components.Schemas)
		for _, name := range names {
			ref := doc.Components.Schemas[name]
			if ref == nil || ref.Value == nil || ref.Value.Example == nil {
				continue
			}
			if err := ref.Value.VisitJSON(ref.Value.Example, openapi3.MultiErrors()); err != nil {
				problems = append(problems, fmt.Sprintf("components.schemas.%s example: %v", name, err))
			}
		}
	}

	if doc.Paths == nil {
		return problems
	}
	for _, path := range sortedKeys(doc.Paths.Map()) {
		item := doc.Paths.Value(path)
		if item == nil {
			continue
		}
		for _, method := range sortedKeys(item.Operations()) {
			op := item.Operations()[method]
			if op == nil {
				continue
			}
			upper := strings.ToUpper(method)
			if op.RequestBody != nil && op.RequestBody.Value != nil {
				for _, ct := range sortedKeys(op.RequestBody.Value.Content) {
					validateMediaType(fmt.Sprintf("%s %s request %s", upper, path, ct), op.RequestBody.Value.Content[ct])
				}
			}
			if op.Responses != nil {
				for _, status := range sortedKeys(op.Responses.Map()) {
					respRef := op.Responses.Value(status)
					if respRef == nil || respRef.Value == nil {
						continue
					}
					for _, ct := range sortedKeys(respRef.Value.Content) {
						validateMediaType(fmt.Sprintf("%s %s response %s %s", upper, path, status, ct), respRef.Value.Content[ct])
					}
				}
			}
		}
	}
	sort.Strings(problems)
	return problems
}

// CheckCompatibility compares current against baseline and returns a list of
// breaking changes. An empty slice means the change is backwards compatible for
// existing clients (agent, panel, player).
func CheckCompatibility(baseline, current *openapi3.T) []string {
	c := &compatChecker{problems: []string{}, stack: map[compatKey]bool{}}
	c.compareDocuments(baseline, current)
	return dedupeSorted(c.problems)
}

type compatDirection int

const (
	directionRequest compatDirection = iota
	directionResponse
)

type compatKey struct {
	baseline *openapi3.Schema
	current  *openapi3.Schema
	dir      compatDirection
}

type compatChecker struct {
	problems []string
	stack    map[compatKey]bool
}

func (c *compatChecker) addf(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *compatChecker) compareDocuments(baseline, current *openapi3.T) {
	// Paths and operations.
	if baseline.Paths != nil {
		for _, path := range sortedKeys(baseline.Paths.Map()) {
			bItem := baseline.Paths.Value(path)
			if bItem == nil {
				continue
			}
			var cItem *openapi3.PathItem
			if current.Paths != nil {
				cItem = current.Paths.Value(path)
			}
			for _, method := range sortedKeys(bItem.Operations()) {
				bOp := bItem.Operations()[method]
				label := strings.ToUpper(method) + " " + path
				if cItem == nil {
					c.addf("path removed: %s", label)
					continue
				}
				cOp := cItem.GetOperation(method)
				if cOp == nil {
					c.addf("operation removed: %s", label)
					continue
				}
				c.compareOperation(label, bOp, cOp)
			}
		}
	}

	// Component schemas.
	if baseline.Components != nil {
		for _, name := range sortedKeys(baseline.Components.Schemas) {
			bRef := baseline.Components.Schemas[name]
			if bRef == nil || bRef.Value == nil {
				continue
			}
			var cRef *openapi3.SchemaRef
			if current.Components != nil {
				cRef = current.Components.Schemas[name]
			}
			if cRef == nil || cRef.Value == nil {
				c.addf("schema removed: components.schemas.%s", name)
				continue
			}
			c.compareSchema("components.schemas."+name, bRef.Value, cRef.Value, directionResponse)
		}
	}
}

func (c *compatChecker) compareOperation(label string, bOp, cOp *openapi3.Operation) {
	// Request body.
	if bOp.RequestBody != nil && bOp.RequestBody.Value != nil {
		bBody := bOp.RequestBody.Value
		if cOp.RequestBody == nil || cOp.RequestBody.Value == nil {
			c.addf("request body removed: %s", label)
		} else {
			cBody := cOp.RequestBody.Value
			if cBody.Required && !bBody.Required {
				c.addf("request body became required: %s", label)
			}
			c.compareContent(label+" request", bBody.Content, cBody.Content, directionRequest)
		}
	} else if cOp.RequestBody != nil && cOp.RequestBody.Value != nil && cOp.RequestBody.Value.Required {
		c.addf("new required request body: %s", label)
	}

	// Responses.
	if bOp.Responses != nil {
		bResponses := bOp.Responses.Map()
		cResponses := map[string]*openapi3.ResponseRef{}
		if cOp.Responses != nil {
			cResponses = cOp.Responses.Map()
		}
		for _, status := range sortedKeys(bResponses) {
			bResp := bResponses[status]
			cResp, ok := cResponses[status]
			if !ok {
				c.addf("response status removed: %s -> %s", label, status)
				continue
			}
			if bResp == nil || bResp.Value == nil || cResp == nil || cResp.Value == nil {
				continue
			}
			c.compareContent(fmt.Sprintf("%s response %s", label, status), bResp.Value.Content, cResp.Value.Content, directionResponse)
		}
	}
}

func (c *compatChecker) compareContent(where string, baseline, current openapi3.Content, dir compatDirection) {
	for _, ct := range sortedKeys(baseline) {
		bMT := baseline[ct]
		if bMT == nil || bMT.Schema == nil || bMT.Schema.Value == nil {
			continue
		}
		cMT, ok := current[ct]
		if !ok || cMT == nil || cMT.Schema == nil || cMT.Schema.Value == nil {
			c.addf("content type removed: %s (%s)", where, ct)
			continue
		}
		c.compareSchema(where+" ("+ct+")", bMT.Schema.Value, cMT.Schema.Value, dir)
	}
}

func (c *compatChecker) compareSchema(where string, baseline, current *openapi3.Schema, dir compatDirection) {
	if baseline == nil || current == nil {
		return
	}
	key := compatKey{baseline: baseline, current: current, dir: dir}
	if c.stack[key] {
		// Cycle in the schema graph: stop recursing.
		return
	}
	c.stack[key] = true
	defer delete(c.stack, key)

	// Type changes.
	bTypes := schemaTypes(baseline)
	cTypes := schemaTypes(current)
	if len(bTypes) > 0 && !reflect.DeepEqual(bTypes, cTypes) {
		c.addf("type changed: %s (%v -> %v)", where, bTypes, cTypes)
	}

	// Format changes.
	if baseline.Format != "" && baseline.Format != current.Format {
		c.addf("format changed: %s (%s -> %s)", where, baseline.Format, current.Format)
	}

	// Enum values removed.
	if len(baseline.Enum) > 0 {
		if len(current.Enum) == 0 {
			c.addf("enum constraint removed: %s", where)
		} else {
			for _, v := range baseline.Enum {
				found := false
				for _, cv := range current.Enum {
					if reflect.DeepEqual(v, cv) {
						found = true
						break
					}
				}
				if !found {
					c.addf("enum value removed: %s (%v)", where, v)
				}
			}
		}
	}

	// Required properties: weakening a required field is breaking for both
	// directions; adding a required request field is breaking for clients.
	currentRequired := stringSet(current.Required)
	baselineRequired := stringSet(baseline.Required)
	for _, req := range baseline.Required {
		if !currentRequired[req] {
			c.addf("required property became optional: %s.%s", where, req)
		}
	}

	// Properties.
	for _, prop := range sortedKeys(baseline.Properties) {
		bProp := baseline.Properties[prop]
		cProp, ok := current.Properties[prop]
		if !ok {
			c.addf("property removed: %s.%s", where, prop)
			continue
		}
		if bProp == nil || cProp == nil || bProp.Value == nil || cProp.Value == nil {
			continue
		}
		c.compareSchema(where+"."+prop, bProp.Value, cProp.Value, dir)
	}
	for _, prop := range sortedKeys(current.Properties) {
		if _, existed := baseline.Properties[prop]; existed {
			continue
		}
		if dir == directionRequest && currentRequired[prop] && !baselineRequired[prop] {
			c.addf("new required request property: %s.%s", where, prop)
		}
	}

	// Arrays.
	if baseline.Items != nil && baseline.Items.Value != nil {
		if current.Items == nil || current.Items.Value == nil {
			c.addf("array items removed: %s", where)
		} else {
			c.compareSchema(where+"[]", baseline.Items.Value, current.Items.Value, dir)
		}
	}

	// Compositions (allOf/oneOf/anyOf): compare by position when counts match.
	c.compareComposition(where+".allOf", baseline.AllOf, current.AllOf, dir)
	c.compareComposition(where+".oneOf", baseline.OneOf, current.OneOf, dir)
	c.compareComposition(where+".anyOf", baseline.AnyOf, current.AnyOf, dir)
}

func (c *compatChecker) compareComposition(where string, baseline, current openapi3.SchemaRefs, dir compatDirection) {
	if len(baseline) == 0 {
		return
	}
	if len(current) != len(baseline) {
		c.addf("composition changed: %s (%d -> %d variants)", where, len(baseline), len(current))
		return
	}
	for i := range baseline {
		if baseline[i] == nil || current[i] == nil || baseline[i].Value == nil || current[i].Value == nil {
			continue
		}
		c.compareSchema(fmt.Sprintf("%s[%d]", where, i), baseline[i].Value, current[i].Value, dir)
	}
}

func schemaTypes(s *openapi3.Schema) []string {
	if s == nil || s.Type == nil {
		return nil
	}
	out := s.Type.Slice()
	sort.Strings(out)
	return out
}

func stringSet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

func dedupeSorted(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	sort.Strings(values)
	out := values[:1]
	for _, v := range values[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
