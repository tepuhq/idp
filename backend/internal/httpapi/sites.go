// Package httpapi exposes the workflows of Tepu as a JSON API.
package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/tepuhq/idp/backend/internal/site"
)

const maxBodyBytes = 4 << 10

// Sites is the workflow behind the routes. *site.Service implements it.
type Sites interface {
	Create(ctx context.Context, name, title string) (site.Site, error)
	Get(ctx context.Context, name string) (site.Site, error)
	Delete(ctx context.Context, name string) error
}

type handler struct {
	sites Sites
}

// New returns the routes of the API.
func New(sites Sites) http.Handler {
	h := &handler{sites: sites}

	r := chi.NewRouter()
	r.Route("/sites", func(r chi.Router) {
		r.Post("/", h.createSite)
		r.Get("/{name}", h.getSite)
		r.Delete("/{name}", h.deleteSite)
	})
	return r
}

type createSiteRequest struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

type siteResponse struct {
	Name   string         `json:"name"`
	Status string         `json:"status"`
	URL    string         `json:"url,omitempty"`
	Steps  []stepResponse `json:"steps"`
}

type stepResponse struct {
	Name string `json:"name"`
	Done bool   `json:"done"`
}

func newSiteResponse(s site.Site) siteResponse {
	resp := siteResponse{Name: s.Name, Status: s.Status, URL: s.URL, Steps: []stepResponse{}}
	for _, step := range s.Steps {
		resp.Steps = append(resp.Steps, stepResponse{Name: step.Name, Done: step.Done})
	}
	return resp
}

func (h *handler) createSite(w http.ResponseWriter, r *http.Request) {
	var req createSiteRequest
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		writeError(w, r, fmt.Errorf("%w: the body must be a JSON object with name and title, up to 4 KB", site.ErrInvalid))
		return
	}

	s, err := h.sites.Create(r.Context(), req.Name, req.Title)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newSiteResponse(s))
}

func (h *handler) getSite(w http.ResponseWriter, r *http.Request) {
	s, err := h.sites.Get(r.Context(), chi.URLParam(r, "name"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newSiteResponse(s))
}

func (h *handler) deleteSite(w http.ResponseWriter, r *http.Request) {
	if err := h.sites.Delete(r.Context(), chi.URLParam(r, "name")); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
