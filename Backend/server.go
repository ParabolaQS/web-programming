package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	var pingErr error
	for attempt := 1; attempt <= 20; attempt++ {
		pingErr = db.Ping()
		if pingErr == nil {
			return db, nil
		}
		log.Printf("waiting for PostgreSQL (attempt %d/20): %v", attempt, pingErr)
		time.Sleep(time.Second)
	}
	db.Close()
	return nil, fmt.Errorf("connect postgres: %w", pingErr)
}

func newApp(dsn, seed, static string) (*App, error) {
	db, err := openPostgres(dsn)
	if err != nil {
		return nil, err
	}
	if _, err = db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	app := &App{
		db:       db,
		static:   static,
		secure:   os.Getenv("FELIS_SECURE_COOKIE") == "true",
		mux:      http.NewServeMux(),
		attempts: map[string]Attempt{},
		rates:    map[string]rateWindow{},
	}
	if err = app.seed(seed); err != nil {
		db.Close()
		return nil, err
	}
	app.routes()
	return app, nil
}

func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, msg string) {
	jsonOut(w, status, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		problem(w, http.StatusBadRequest, "Please send a valid JSON request.")
		return false
	}
	if d.Decode(&struct{}{}) != io.EOF {
		problem(w, http.StatusBadRequest, "Only one JSON object is allowed.")
		return false
	}
	return true
}

func (a *App) internal(w http.ResponseWriter, err error) {
	log.Printf("request error: %v", err)
	problem(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Cache-Control", "no-store")
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			allowed := os.Getenv("FELIS_DEV_ORIGIN")
			if err != nil || (u.Host != r.Host && origin != allowed) {
				problem(w, http.StatusForbidden, "Request origin is not allowed.")
				return
			}
		}
	}

	a.mux.ServeHTTP(w, r)
}

func (a *App) routes() {
	a.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := a.db.Ping(); err != nil {
			a.internal(w, err)
			return
		}
		jsonOut(w, http.StatusOK, map[string]string{"status": "ok", "database": "postgres"})
	})

	// Catalog & public data
	a.mux.HandleFunc("GET /api/catalog", a.catalog)
	a.mux.HandleFunc("GET /api/breeds", a.listBreeds)
	a.mux.HandleFunc("GET /api/breeds/{id}", a.getBreed)
	a.mux.HandleFunc("GET /api/stats", a.stats)

	// Authentication
	a.mux.HandleFunc("POST /api/auth/register", a.register)
	a.mux.HandleFunc("POST /api/auth/login", a.login)
	a.mux.HandleFunc("POST /api/auth/logout", a.logout)

	// Administrator authentication & session verification
	a.mux.HandleFunc("POST /api/admin/login", a.adminLogin)
	a.mux.HandleFunc("GET /api/admin/me", a.adminSession)

	// User profile & personalization
	a.mux.HandleFunc("GET /api/me", a.me)
	a.mux.HandleFunc("PATCH /api/me", a.updateMe)
	a.mux.HandleFunc("PUT /api/me/favorites/{id}", a.favorite)
	a.mux.HandleFunc("DELETE /api/me/favorites/{id}", a.favorite)
	a.mux.HandleFunc("POST /api/me/history/{id}", a.history)
	a.mux.HandleFunc("POST /api/me/collections", a.collectionCreate)
	a.mux.HandleFunc("DELETE /api/me/collections/{id}", a.collectionDelete)
	a.mux.HandleFunc("PUT /api/me/collections/{id}/breeds/{breed}", a.collectionBreed)
	a.mux.HandleFunc("DELETE /api/me/collections/{id}/breeds/{breed}", a.collectionBreed)

	// Quiz
	a.mux.HandleFunc("POST /api/quiz", a.quiz)
	a.mux.HandleFunc("POST /api/quiz/{id}/submit", a.quizSubmit)

	// Curator / admin management
	a.mux.HandleFunc("POST /api/admin/breeds", a.adminBreed)
	a.mux.HandleFunc("PUT /api/admin/breeds/{id}", a.adminBreed)
	a.mux.HandleFunc("DELETE /api/admin/breeds/{id}", a.adminBreed)
	a.mux.HandleFunc("PUT /api/admin/countries/{id}", a.adminCountry)
	a.mux.HandleFunc("DELETE /api/admin/countries/{id}", a.adminCountry)
	a.mux.HandleFunc("PUT /api/admin/classifications/{id}", a.adminClass)
	a.mux.HandleFunc("DELETE /api/admin/classifications/{id}", a.adminClass)

	// Fallback for unknown API routes
	a.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		problem(w, http.StatusNotFound, "That API route does not exist.")
	})

	// Optional static SPA hosting (when not served separately by Nginx)
	if a.static != "" {
		if info, err := os.Stat(a.static); err == nil && info.IsDir() {
			fs := http.FileServer(http.Dir(a.static))
			a.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet && r.Method != http.MethodHead {
					problem(w, http.StatusMethodNotAllowed, "Method not allowed.")
					return
				}
				p := filepath.Join(a.static, filepath.Clean("/"+r.URL.Path))
				if _, err := os.Stat(p); err != nil && !strings.Contains(filepath.Base(r.URL.Path), ".") {
					http.ServeFile(w, r, filepath.Join(a.static, "index.html"))
					return
				}
				fs.ServeHTTP(w, r)
			})
			return
		}
	}

	a.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		problem(w, http.StatusNotFound, "Not found. Use the frontend service or /api/* endpoints.")
	})
}
