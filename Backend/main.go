package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}

func main() {
	dsn := env("DATABASE_URL", env("FELIS_DATABASE_URL", "postgres://felis:felis_secret@127.0.0.1:5432/felis?sslmode=disable"))

	app, err := newApp(
		dsn,
		env("FELIS_SEED", "../DataBase/seed.json"),
		os.Getenv("FELIS_STATIC"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer app.db.Close()

	if email := os.Getenv("FELIS_ADMIN_EMAIL"); email != "" {
		if err := app.ensureAdmin(email, os.Getenv("FELIS_ADMIN_PASSWORD"), env("FELIS_ADMIN_NAME", "FELIS Curator")); err != nil {
			log.Fatal(err)
		}
		log.Printf("Administrator account verified for %s", email)
	}

	server := &http.Server{
		Addr:              env("FELIS_ADDR", ":8080"),
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("FELIS API is ready at http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
