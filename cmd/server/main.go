package main

import (
	"log"
	"net/http"

	"github.com/arctik12/featureflags/internal/flag"
	"github.com/arctik12/featureflags/internal/httpapi"
)

func main() {
	memoryRepository := flag.NewMemoryRepository()
	service := flag.NewService(memoryRepository)
	handler := httpapi.NewHandler(service)
	router := httpapi.NewRouter(handler)
	srv := http.Server{Addr: ":8080", Handler: router}
	log.Fatal(srv.ListenAndServe())
}
