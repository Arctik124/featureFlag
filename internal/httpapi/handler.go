package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/arctik12/featureflags/internal/flag"
)

type Handler struct {
	service *flag.Service
}

func NewHandler(service *flag.Service) *Handler {
	return &Handler{service}
}

func (h *Handler) CreateFlag(w http.ResponseWriter, r *http.Request) {
	var f flag.Flag

	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateFlag(r.Context(), f); err != nil {
		processError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetFlag(w http.ResponseWriter, r *http.Request) {

	key := r.PathValue("key")

	flagResult, err := h.service.GetFlag(r.Context(), key)
	if err != nil {
		processError(w, err)
		return
	}

	flagJSON, err := json.Marshal(flagResult)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(flagJSON)
	if err != nil {
		//log later
		return
	}
}

func (h *Handler) GetFlagList(w http.ResponseWriter, r *http.Request) {

	flagResult, err := h.service.ListFlags(r.Context())
	if err != nil {
		processError(w, err)
		return
	}

	flagsJSON, err := json.Marshal(flagResult)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(flagsJSON)
	if err != nil {
		//log later
		return
	}
}

func processError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, flag.ErrInvalidFlagKey):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, flag.ErrDuplicateFlag):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, flag.ErrFlagNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
