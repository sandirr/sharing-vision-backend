package main

import (
	"log"
	"os"
)

func main() {
	db, err := openDatabase(env("DB_NAME", "article"))
	if err != nil {
		log.Fatalf("database belum siap: %v", err)
	}
	defer db.Close()

	// Bawaannya hanya bisa dibuka dari komputer ini, karena API belum punya login.
	if err := newRouter(db).Run(env("ADDR", "127.0.0.1:8000")); err != nil {
		log.Fatal(err)
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
