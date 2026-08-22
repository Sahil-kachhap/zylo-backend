package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Sahil-kachhap/zylo-backend/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	fmt.Println(os.Args[1])
	if len(os.Args) < 2 {
		log.Fatal("usage: migrate <up | down>")
	}
	cfg := config.MustLoad()
	m, err := migrate.New(
		"file://migrations",
		cfg.DatabaseURL)

	if err != nil {
		log.Fatalf("migration.new: %v", err)
	}



	switch os.Args[1] {
	case "up":
		if err:= m.Up(); err != nil {
			log.Fatal(err)
		}
	case "down":
		if err := m.Steps(-1); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown command: %s", os.Args[1])
	}

	fmt.Printf("Running Database Migrations")
}
