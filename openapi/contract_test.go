package openapi

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

func TestEmbeddedSpecIsValid(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := len(doc.Paths.Map()); got != 28 {
		t.Errorf("paths = %d, want 28", got)
	}
	if doc.Components == nil || len(doc.Components.Schemas) < 40 {
		t.Errorf("expected at least 40 component schemas, got %d", len(doc.Components.Schemas))
	}
	if problems := ValidateExamples(doc); len(problems) > 0 {
		t.Errorf("ValidateExamples() problems = %v", problems)
	}
	baseline, err := LoadBaseline()
	if err != nil {
		t.Fatalf("LoadBaseline() error = %v", err)
	}
	if breaking := CheckCompatibility(baseline, doc); len(breaking) > 0 {
		t.Errorf("baseline is not compatible with current spec: %v", breaking)
	}
}

func TestParseRejectsBrokenReference(t *testing.T) {
	spec := []byte(`
openapi: 3.1.0
info:
  title: broken
  version: 1.0.0
paths:
  /ping:
    get:
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DoesNotExist'
`)
	if _, err := Parse(spec); err == nil {
		t.Fatal("Parse() succeeded for a broken $ref, want error")
	}
}

func TestParseRejectsInvalidSchema(t *testing.T) {
	spec := []byte(`
openapi: 3.1.0
info:
  title: invalid
  version: 1.0.0
paths: {}
components:
  schemas:
    Thing:
      type: not-a-real-type
`)
	if _, err := Parse(spec); err == nil {
		t.Fatal("Parse() succeeded for an invalid schema type, want error")
	}
}

func TestSchemaValidationDetectsMissingRequiredAndInvalidEnum(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	user := doc.Components.Schemas["UserSummary"].Value
	if user == nil {
		t.Fatal("UserSummary schema not found")
	}
	missing := map[string]any{"email": "a@example.com", "status": "active"}
	if err := user.VisitJSON(missing, openapi3.MultiErrors()); err == nil {
		t.Error("missing required field 'id' was accepted")
	}
	invalidEnum := map[string]any{"id": "11111111-1111-4111-8111-111111111111", "email": "a@example.com", "status": "bogus"}
	if err := user.VisitJSON(invalidEnum, openapi3.MultiErrors()); err == nil {
		t.Error("invalid enum value for status was accepted")
	}
	valid := map[string]any{"id": "11111111-1111-4111-8111-111111111111", "email": "a@example.com", "status": "active"}
	if err := user.VisitJSON(valid, openapi3.MultiErrors()); err != nil {
		t.Errorf("valid UserSummary rejected: %v", err)
	}
}

func TestValidateExamplesReportsBadExample(t *testing.T) {
	doc := mustLoad(t, SpecYAML)
	// Corrupt an example: LoginRequest example without password.
	op := doc.Paths.Value("/auth/login").Post
	mt := op.RequestBody.Value.Content["application/json"]
	mt.Example = map[string]any{"email": "operator-a@samba.test"}
	problems := ValidateExamples(doc)
	if len(problems) == 0 {
		t.Fatal("ValidateExamples() did not report the invalid example")
	}
	found := false
	for _, p := range problems {
		if strings.Contains(p, "/auth/login") && strings.Contains(p, "password") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a password validation problem, got %v", problems)
	}
}

func TestCompatibilityDetectsRemovedPath(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		delete(asMap(root["paths"]), "/device/enroll")
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "path removed: POST /device/enroll")
}

func TestCompatibilityDetectsRemovedOperation(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		delete(asMap(asMap(root["paths"])["/device/heartbeat"]), "post")
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "operation removed: POST /device/heartbeat")
}

func TestCompatibilityDetectsRemovedResponseStatus(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		responses := asMap(asMap(asMap(asMap(root["paths"])["/enrollments"])["post"])["responses"])
		delete(responses, "201")
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "response status removed: POST /enrollments -> 201")
}

func TestCompatibilityDetectsNewRequiredRequestProperty(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		schema := asMap(asMap(asMap(root["components"])["schemas"])["EnrollRequest"])
		schema["required"] = append(asSlice(schema["required"]), "newRequired")
		props := asMap(schema["properties"])
		props["newRequired"] = map[string]any{"type": "string"}
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "new required request property: POST /device/enroll request (application/json).newRequired")
}

func TestCompatibilityDetectsRemovedResponseProperty(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		schema := asMap(asMap(asMap(root["components"])["schemas"])["EnrollResponse"])
		delete(asMap(schema["properties"]), "token")
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "property removed: components.schemas.EnrollResponse.token")
}

func TestCompatibilityDetectsTypeAndEnumChanges(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		schemas := asMap(asMap(root["components"])["schemas"])
		enroll := asMap(schemas["EnrollRequest"])
		asMap(enroll["properties"])["hostname"] = map[string]any{"type": "integer"}
		user := asMap(schemas["UserSummary"])
		status := asMap(asMap(user["properties"])["status"])
		status["enum"] = []any{"active"}
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "type changed: POST /device/enroll request (application/json).hostname")
	assertContains(t, breaking, "enum value removed: components.schemas.UserSummary.status (disabled)")
}

func TestCompatibilityDetectsRequiredFieldMadeOptional(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		schema := asMap(asMap(asMap(root["components"])["schemas"])["EnrollRequest"])
		required := asSlice(schema["required"])
		out := make([]any, 0, len(required))
		for _, v := range required {
			if v != "hostname" {
				out = append(out, v)
			}
		}
		schema["required"] = out
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	assertContains(t, breaking, "required property became optional: POST /device/enroll request (application/json).hostname")
}

func TestCompatibilityAllowsAdditiveChanges(t *testing.T) {
	doc := mutateSpec(t, func(root map[string]any) {
		schemas := asMap(asMap(root["components"])["schemas"])
		// New optional property in a response schema.
		enrollResp := asMap(schemas["EnrollResponse"])
		asMap(enrollResp["properties"])["debugInfo"] = map[string]any{"type": "string"}
		// New optional property in a request schema.
		enrollReq := asMap(schemas["EnrollRequest"])
		asMap(enrollReq["properties"])["optionalHint"] = map[string]any{"type": "string"}
		// New path with its own schema.
		schemas["PingResponse"] = map[string]any{
			"type":     "object",
			"required": []any{"ok"},
			"properties": map[string]any{
				"ok": map[string]any{"type": "boolean"},
			},
		}
		asMap(root["paths"])["/ping"] = map[string]any{
			"get": map[string]any{
				"responses": map[string]any{
					"200": map[string]any{
						"description": "pong",
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/PingResponse"},
							},
						},
					},
				},
			},
		}
	})
	breaking := CheckCompatibility(mustLoad(t, BaselineYAML), doc)
	if len(breaking) > 0 {
		t.Errorf("additive changes flagged as breaking: %v", breaking)
	}
}

func mustLoad(t *testing.T, raw []byte) *openapi3.T {
	t.Helper()
	doc, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return doc
}

// mutateSpec parses the embedded spec into generic YAML maps, applies mutate,
// and returns the validated document.
func mutateSpec(t *testing.T, mutate func(root map[string]any)) *openapi3.T {
	t.Helper()
	var root map[string]any
	if err := yaml.Unmarshal(SpecYAML, &root); err != nil {
		t.Fatalf("unmarshal spec: %v", err)
	}
	mutate(root)
	raw, err := yaml.Marshal(root)
	if err != nil {
		t.Fatalf("marshal spec: %v", err)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse(mutated) error = %v", err)
	}
	return doc
}

func asMap(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		panic("expected map[string]any")
	}
	return m
}

func asSlice(v any) []any {
	s, ok := v.([]any)
	if !ok {
		panic("expected []any")
	}
	return s
}

func assertContains(t *testing.T, problems []string, want string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, want) {
			return
		}
	}
	t.Errorf("expected breaking change containing %q, got %v", want, problems)
}
