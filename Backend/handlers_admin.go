package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var (
	slugRe        = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	countryCodeRe = regexp.MustCompile(`^[A-Z]{2}$`)
)

func safeURL(s string) bool {
	if strings.HasPrefix(s, "/assets/") && !strings.Contains(s, "..") {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

func validBreed(b Breed) bool {
	if !slugRe.MatchString(b.ID) || len(b.ID) > 80 ||
		len(strings.TrimSpace(b.Name)) < 2 || len(b.Name) > 100 ||
		len(b.CountryCode) != 2 || b.Classification == "" ||
		b.Size == "" || b.Coat == "" || b.Summary == "" ||
		b.LifespanMin < 1 || b.LifespanMax < b.LifespanMin || b.LifespanMax > 40 ||
		b.WeightMin <= 0 || b.WeightMax < b.WeightMin || b.WeightMax > 30 ||
		b.Energy < 1 || b.Energy > 5 ||
		b.Affection < 1 || b.Affection > 5 ||
		b.Grooming < 1 || b.Grooming > 5 {
		return false
	}
	for _, pic := range b.Images {
		if !safeURL(pic.Src) || len(pic.Alt) < 2 || (pic.URL != "" && !safeURL(pic.URL)) {
			return false
		}
	}
	for _, src := range b.Sources {
		if !safeURL(src) {
			return false
		}
	}
	return true
}

func (a *App) adminBreed(w http.ResponseWriter, r *http.Request) {
	if a.require(w, r, true) == nil {
		return
	}
	id := r.PathValue("id")
	if r.Method == http.MethodDelete {
		res, err := a.db.Exec("DELETE FROM breeds WHERE id = $1", id)
		if err != nil {
			a.internal(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			problem(w, http.StatusNotFound, "Breed not found.")
			return
		}
		jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	var b Breed
	if !decode(w, r, &b) {
		return
	}
	if !validBreed(b) || (id != "" && b.ID != id) {
		problem(w, http.StatusBadRequest, "Check the required fields, numeric ranges, slug, and HTTPS or local asset image URLs.")
		return
	}

	var exists int
	err := a.db.QueryRow("SELECT 1 FROM breeds WHERE id = $1", b.ID).Scan(&exists)
	if r.Method == http.MethodPost && err == nil {
		problem(w, http.StatusConflict, "This breed ID already exists.")
		return
	}
	if r.Method == http.MethodPut && err != nil {
		problem(w, http.StatusNotFound, "Breed not found.")
		return
	}

	tx, err := a.db.Begin()
	if err != nil {
		a.internal(w, err)
		return
	}
	defer tx.Rollback()

	if err = saveBreed(tx, b); err != nil {
		if isPgErrorCode(err, "23503") || isPgErrorCode(err, "23514") {
			problem(w, http.StatusBadRequest, "Select an existing country and classification, and check the breed fields.")
			return
		}
		a.internal(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, b)
}

func (a *App) adminCountry(w http.ResponseWriter, r *http.Request) {
	if a.require(w, r, true) == nil {
		return
	}
	id := r.PathValue("id")
	if r.Method == http.MethodDelete {
		res, err := a.db.Exec("DELETE FROM countries WHERE code = $1", id)
		if err != nil {
			if isPgErrorCode(err, "23503") {
				problem(w, http.StatusConflict, "Move or delete breeds in this country first.")
				return
			}
			a.internal(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			problem(w, http.StatusNotFound, "Country not found.")
			return
		}
		jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	var c Country
	if !decode(w, r, &c) {
		return
	}
	if c.Code != id || !countryCodeRe.MatchString(c.Code) ||
		len(strings.TrimSpace(c.Name)) < 2 || c.Region == "" ||
		c.Lat < -90 || c.Lat > 90 || c.Lng < -180 || c.Lng > 180 {
		problem(w, http.StatusBadRequest, "Use a two-letter uppercase country code and valid country details.")
		return
	}

	_, err := a.db.Exec(
		`INSERT INTO countries(code, name, region, lat, lng, description)
		 VALUES($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (code) DO UPDATE SET
		 	name = EXCLUDED.name,
		 	region = EXCLUDED.region,
		 	lat = EXCLUDED.lat,
		 	lng = EXCLUDED.lng,
		 	description = EXCLUDED.description`,
		c.Code, c.Name, c.Region, c.Lat, c.Lng, c.Description,
	)
	if err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, c)
}

func (a *App) adminClass(w http.ResponseWriter, r *http.Request) {
	if a.require(w, r, true) == nil {
		return
	}
	id := r.PathValue("id")
	if r.Method == http.MethodDelete {
		res, err := a.db.Exec("DELETE FROM classifications WHERE name = $1", id)
		if err != nil {
			if isPgErrorCode(err, "23503") {
				problem(w, http.StatusConflict, "Move or delete breeds in this classification first.")
				return
			}
			a.internal(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			problem(w, http.StatusNotFound, "Classification not found.")
			return
		}
		jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	var payload struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decode(w, r, &payload) {
		return
	}
	if payload.Name != id || len(strings.TrimSpace(payload.Name)) < 2 || len(payload.Name) > 80 {
		problem(w, http.StatusBadRequest, "Check the classification name.")
		return
	}

	_, err := a.db.Exec(
		"INSERT INTO classifications(name, description) VALUES($1, $2) ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description",
		payload.Name, payload.Description,
	)
	if err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, payload)
}
