package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/arctik12/featureflags/internal/config"
	"github.com/arctik12/featureflags/internal/flag"
	"github.com/arctik12/featureflags/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	defer pool.Close()
	if err != nil {
		log.Fatal(err)
	}
	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to postgres")

	memoryRepository := flag.NewPostgresRepository(pool)
	service := flag.NewService(memoryRepository)
	handler := httpapi.NewHandler(service)
	router := httpapi.NewRouter(handler)

	srv := http.Server{Addr: cfg.ServerAddress, Handler: router}
	fmt.Println(fmt.Sprintf("Starting server at port%s", cfg.ServerAddress))
	log.Fatal(srv.ListenAndServe())
}
