package shortener

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/Gurrag09847/url_short/internal/pkg/httpx"
	"github.com/gobigbang/binder"
)

type Handler interface {
	CreateURL(w http.ResponseWriter, r *http.Request)
	GetURLByCode(w http.ResponseWriter, r *http.Request)
	UpdateURL(w http.ResponseWriter, r *http.Request)
	DeleteURL(w http.ResponseWriter, r *http.Request)
	GetURLStats(w http.ResponseWriter, r *http.Request)
}

type handler struct {
	service Service
}

func NewHandler(db *sql.DB) Handler {
	return &handler{
		service: NewService(db),
	}
}

func (h *handler) CreateURL(w http.ResponseWriter, r *http.Request) {

	var req CreateURLRequest
	if err := binder.BindHttpBody(r, &req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.URL == "" {
		h.respondError(w, http.StatusBadRequest, "an url must be provided")
		return
	}

	url, err := h.service.CreateURL(req.URL)

	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, url)
}

func (h *handler) GetURLByCode(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")

	if shortCode == "" {
		h.respondError(w, http.StatusBadRequest, "short_code is required")
		return
	}

	url, err := h.service.GetURLByShortCode(shortCode)

	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, url)
}

func (h *handler) UpdateURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")

	if shortCode == "" {
		h.respondError(w, http.StatusBadRequest, "short_code is required")
		return
	}

	var req UpdateURLRequest
	if err := binder.BindHttpBody(r, &req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
	}

	if req.URL == "" {
		h.respondError(w, http.StatusBadRequest, "URL is required")
		return
	}

	url, err := h.service.UpdateURL(shortCode, req.URL)

	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, url)
}

func (h *handler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		h.respondError(w, http.StatusBadRequest, "short_code is required")
		return
	}

	if err := h.service.DeleteURL(shortCode); err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) GetURLStats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		h.respondError(w, http.StatusBadRequest, "short_code is required")
		return
	}

	stats, err := h.service.GetURLStats(shortCode)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, stats)
}

// handleServiceError centralizes service error handling
func (h *handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidURL):
		h.respondError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrURLNotFound):
		h.respondError(w, http.StatusNotFound, err.Error())
	default:
		h.respondError(w, http.StatusInternalServerError, "internal server error")
	}
}

// respondError sends a standardized error response
func (h *handler) respondError(w http.ResponseWriter, status int, message string) {
	httpx.JSON(w, status, httpx.M{"message": message})
}
