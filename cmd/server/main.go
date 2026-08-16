package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/arctik12/featureflags/internal/flag"
	"github.com/arctik12/featureflags/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	pool, err := pgxpool.New(context.Background(), "postgres://featureflags:featureflags@localhost:5432/featureflags?sslmode=disable")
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

	port := ":8080"
	srv := http.Server{Addr: port, Handler: router}
	fmt.Println(fmt.Sprintf("Starting server at port%s", port))
	log.Fatal(srv.ListenAndServe())
}
