//go:build integration

package httpapi_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/sambamedia/samba-media/openapi"
)

// contractChecker validates live requests and responses against the published
// OpenAPI v1 contract using kin-openapi's router and request/response filters.
type contractChecker struct {
	router routers.Router
	opts   *openapi3filter.Options
}

func newContractChecker(t *testing.T, baseURL string) *contractChecker {
	t.Helper()
	doc, err := openapi.Load()
	if err != nil {
		t.Fatalf("openapi.Load: %v", err)
	}
	// Point the spec servers at the live test server so real URLs route:
	// /v1/* uses the global server; /healthz and /readyz override with "/".
	doc.Servers = openapi3.Servers{{URL: baseURL + "/v1"}}
	if doc.Paths != nil {
		for _, path := range []string{"/healthz", "/readyz"} {
			if item := doc.Paths.Value(path); item != nil {
				item.Servers = openapi3.Servers{{URL: baseURL}}
			}
		}
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatalf("gorillamux.NewRouter: %v", err)
	}
	return &contractChecker{
		router: router,
		opts: &openapi3filter.Options{
			AuthenticationFunc:    openapi3filter.NoopAuthenticationFunc,
			MultiError:            true,
			IncludeResponseStatus: true,
		},
	}
}

// contractDoer is an http.Client Doer that validates every request and
// response exchanged by the generated OpenAPI client.
type contractDoer struct {
	next    *http.Client
	checker *contractChecker
}

func (d *contractDoer) Do(req *http.Request) (*http.Response, error) {
	var reqBody []byte
	if req.Body != nil {
		var err error
		reqBody, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("contract: read request body: %w", err)
		}
		_ = req.Body.Close()
		req.Body = io.NopCloser(bytes.NewReader(reqBody))
	}

	route, pathParams, err := d.checker.router.FindRoute(req.Clone(req.Context()))
	if err != nil {
		return nil, fmt.Errorf("contract: route %s %s: %w", req.Method, req.URL.Path, err)
	}

	validateReq := req.Clone(req.Context())
	if reqBody != nil {
		validateReq.Body = io.NopCloser(bytes.NewReader(reqBody))
	}
	input := &openapi3filter.RequestValidationInput{
		Request:    validateReq,
		PathParams: pathParams,
		Route:      route,
		Options:    d.checker.opts,
	}
	if err := openapi3filter.ValidateRequest(req.Context(), input); err != nil {
		return nil, fmt.Errorf("contract: request %s %s: %w", req.Method, req.URL.Path, err)
	}

	resp, err := d.next.Do(req)
	if err != nil {
		return nil, err
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("contract: read response body: %w", err)
	}
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(respBody))

	respReq := req.Clone(req.Context())
	if reqBody != nil {
		respReq.Body = io.NopCloser(bytes.NewReader(reqBody))
	}
	respInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    respReq,
			PathParams: pathParams,
			Route:      route,
			Options:    d.checker.opts,
		},
		Status:  resp.StatusCode,
		Header:  resp.Header,
		Body:    io.NopCloser(bytes.NewReader(respBody)),
		Options: d.checker.opts,
	}
	if err := openapi3filter.ValidateResponse(req.Context(), respInput); err != nil {
		return nil, fmt.Errorf("contract: response %s %s -> %d: %w", req.Method, req.URL.Path, resp.StatusCode, err)
	}
	return resp, nil
}
