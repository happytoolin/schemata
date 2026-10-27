package main

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/jsonschema"
)

func TestSignupHandler(t *testing.T) {
	schema, err := jsonschema.Compile([]byte(signupSchema))
	if err != nil {
		t.Fatal(err)
	}
	handler := signupHandler(schema)
	for _, tc := range []struct {
		name   string
		body   string
		status int
		issues []velo.Issue
	}{
		{"valid", `{"name":"Ada","age":18.0}`, http.StatusNoContent, nil},
		{"invalid", `{"name":"Al","age":17}`, http.StatusUnprocessableEntity, []velo.Issue{{Path: "/name", Rule: "minLength"}, {Path: "/age", Rule: "minimum"}}},
		{"missing", `{}`, http.StatusUnprocessableEntity, []velo.Issue{{Path: "/name", Rule: "required"}, {Path: "/age", Rule: "required"}}},
		{"duplicate", `{"name":"Ada","age":17,"age":18}`, http.StatusBadRequest, []velo.Issue{{Path: "/age", Rule: "json"}}},
		{"malformed", `{"name":"Ada","age":`, http.StatusBadRequest, []velo.Issue{{Path: "/age", Rule: "json"}}},
		{"oversize", strings.Repeat(" ", 64<<10) + `{}`, http.StatusRequestEntityTooLarge, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(tc.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status %d; want %d: %s", response.Code, tc.status, response.Body)
			}
			if tc.issues != nil {
				var got []velo.Issue
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || !slices.Equal(got, tc.issues) {
					t.Fatalf("issues %v; want %v: %v", got, tc.issues, err)
				}
				if response.Header().Get("Content-Type") != "application/json" {
					t.Fatal("missing JSON content type")
				}
			}
		})
	}
}
