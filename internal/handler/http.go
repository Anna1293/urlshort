package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Anna1293/urlshort/internal/model"
	"github.com/Anna1293/urlshort/internal/repository"
	"github.com/Anna1293/urlshort/internal/service"
	"github.com/go-chi/chi/v5"
)

type API struct {
	svc *service.Shortener
}

func NewAPI(svc *service.Shortener) *API {
	return &API{svc: svc}
}

func (a *API) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/links", a.createLink)
	r.Get("/links/{code}", a.getLink)
	return r
}

func (a *API) createLink(w http.ResponseWriter, r *http.Request) {
	var req model.CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	link, err := a.svc.Create(r.Context(), req.URL)
	if errors.Is(err, service.ErrInvalidURL) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid url"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusCreated, link)
}

func (a *API) getLink(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	link, err := a.svc.Get(r.Context(), code)
	if errors.Is(err, repository.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, link)
}

func (a *API) Redirect(svc *service.Shortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := chi.URLParam(r, "code")
		original, err := svc.Resolve(r.Context(), code)
		if errors.Is(err, repository.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, original, http.StatusFound)
	}
}

func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
