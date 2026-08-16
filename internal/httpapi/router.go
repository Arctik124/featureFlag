package httpapi

import (
	"net/http"
)

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/flags", handler.GetFlagList)
	mux.HandleFunc("GET /api/v1/flags/{key}", handler.GetFlag)
	mux.HandleFunc("POST /api/v1/flags", handler.CreateFlag)
	return mux
}
