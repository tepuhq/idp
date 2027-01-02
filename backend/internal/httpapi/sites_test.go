package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tepuhq/idp/backend/internal/site"
)

// fakeSites returns the same site and error for every operation.
type fakeSites struct {
	site site.Site
	err  error
}

func (f fakeSites) Create(context.Context, string, string) (site.Site, error) { return f.site, f.err }
func (f fakeSites) Get(context.Context, string) (site.Site, error)            { return f.site, f.err }
func (f fakeSites) Delete(context.Context, string) error                      { return f.err }

func send(sites Sites, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(sites).ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

const validBody = `{"name":"demo","title":"Hello"}`

func TestSuccess(t *testing.T) {
	sites := fakeSites{site: site.Site{
		Name: "demo", Status: site.StatusReady, URL: "http://demo.example/",
		Steps: []site.Step{{Name: "bucket", Done: true}},
	}}
	siteJSON := `{"name":"demo","status":"ready","url":"http://demo.example/","steps":[{"name":"bucket","done":true}]}`

	tests := []struct {
		method, path, body string
		wantStatus         int
		wantBody           string
	}{
		{"POST", "/sites", validBody, http.StatusCreated, siteJSON},
		{"GET", "/sites/demo", "", http.StatusOK, siteJSON},
		{"DELETE", "/sites/demo", "", http.StatusNoContent, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			rec := send(sites, tt.method, tt.path, tt.body)
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != tt.wantStatus || got != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, got, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	secret := errors.New("original AWS error")

	tests := []struct {
		name, body string
		err        error
		wantStatus int
		wantCode   string
		wantStep   string
	}{
		{"malformed JSON", `{"name":`, nil, 400, "invalid_request", ""},
		{"body too large", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, nil, 400, "invalid_request", ""},
		{"invalid name", validBody, site.ErrInvalid, 400, "invalid_request", ""},
		{"not found", validBody, site.ErrNotFound, 404, "not_found", ""},
		{"already exists", validBody, site.ErrAlreadyExists, 409, "already_exists", ""},
		{"not managed", validBody, site.ErrNotManaged, 409, "not_managed", ""},
		{"step failed", validBody, &site.StepError{Step: "index", Err: secret}, 502, "step_failed", "index"},
		{"unexpected", validBody, secret, 500, "internal_error", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(fakeSites{err: tt.err}, "POST", "/sites", tt.body)

			if strings.Contains(rec.Body.String(), secret.Error()) {
				t.Errorf("the response exposes the original error: %s", rec.Body)
			}
			var got errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tt.wantStatus || got.Error.Code != tt.wantCode || got.Error.Step != tt.wantStep {
				t.Errorf("got %d %+v, want %d %s %q", rec.Code, got.Error, tt.wantStatus, tt.wantCode, tt.wantStep)
			}
		})
	}
}
