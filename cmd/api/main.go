package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Sahil-kachhap/zylo-backend/internal/config"
	"github.com/Sahil-kachhap/zylo-backend/internal/db"
	"github.com/Sahil-kachhap/zylo-backend/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	fmt.Println(("database connected"))

	lh := handlers.NewListingHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)

    srv := http.Server{
		Addr: ":"+ cfg.Port,
		Handler: mux,
		ReadTimeout: time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout: time.Second * 60,
	}
	log.Printf("Server is listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}