package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

//go:embed schema.sql
var schema string

func isPgErrorCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func (a *App) seed(path string) error {
	var done string
	if a.db.QueryRow("SELECT value FROM metadata WHERE key = $1", "seeded").Scan(&done) == nil {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var seed struct {
		Countries []Country `json:"countries"`
		Breeds    []Breed   `json:"breeds"`
	}
	if err = json.Unmarshal(data, &seed); err != nil {
		return err
	}

	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, name := range []string{"Native", "Landrace", "Selectively developed"} {
		if _, err = tx.Exec(
			"INSERT INTO classifications(name) VALUES($1) ON CONFLICT (name) DO NOTHING",
			name,
		); err != nil {
			return err
		}
	}
	for _, c := range seed.Countries {
		if _, err = tx.Exec(
			"INSERT INTO countries(code, name, region, lat, lng, description) VALUES($1, $2, $3, $4, $5, $6) ON CONFLICT (code) DO NOTHING",
			c.Code, c.Name, c.Region, c.Lat, c.Lng, c.Description,
		); err != nil {
			return err
		}
	}
	for _, b := range seed.Breeds {
		if err = saveBreed(tx, b); err != nil {
			return fmt.Errorf("seed %s: %w", b.ID, err)
		}
	}
	if _, err = tx.Exec(
		"INSERT INTO metadata(key, value) VALUES($1, $2) ON CONFLICT (key) DO NOTHING",
		"seeded", "1",
	); err != nil {
		return err
	}

	return tx.Commit()
}

func saveBreed(tx *sql.Tx, b Breed) error {
	_, err := tx.Exec(`
		INSERT INTO breeds(
			id, name, country_code, classification, size, coat,
			lifespan_min, lifespan_max, weight_min, weight_max,
			energy, affection, grooming, summary, history, care, health
		) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		ON CONFLICT (id) DO UPDATE SET
			name=EXCLUDED.name,
			country_code=EXCLUDED.country_code,
			classification=EXCLUDED.classification,
			size=EXCLUDED.size,
			coat=EXCLUDED.coat,
			lifespan_min=EXCLUDED.lifespan_min,
			lifespan_max=EXCLUDED.lifespan_max,
			weight_min=EXCLUDED.weight_min,
			weight_max=EXCLUDED.weight_max,
			energy=EXCLUDED.energy,
			affection=EXCLUDED.affection,
			grooming=EXCLUDED.grooming,
			summary=EXCLUDED.summary,
			history=EXCLUDED.history,
			care=EXCLUDED.care,
			health=EXCLUDED.health`,
		b.ID, b.Name, b.CountryCode, b.Classification, b.Size, b.Coat,
		b.LifespanMin, b.LifespanMax, b.WeightMin, b.WeightMax,
		b.Energy, b.Affection, b.Grooming, b.Summary, b.History, b.Care, b.Health,
	)
	if err != nil {
		return err
	}

	if _, err = tx.Exec("DELETE FROM breed_tags WHERE breed_id = $1", b.ID); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM images WHERE breed_id = $1", b.ID); err != nil {
		return err
	}

	tagGroups := map[string][]string{
		"color":       b.Colors,
		"temperament": b.Temperament,
		"recognition": b.Recognition,
		"source":      b.Sources,
	}
	for kind, tags := range tagGroups {
		for _, tag := range tags {
			clean := strings.TrimSpace(tag)
			if clean == "" {
				continue
			}
			if _, err = tx.Exec(
				"INSERT INTO breed_tags(breed_id, kind, label) VALUES($1, $2, $3) ON CONFLICT (breed_id, kind, label) DO NOTHING",
				b.ID, kind, clean,
			); err != nil {
				return err
			}
		}
	}

	for i, pic := range b.Images {
		if _, err = tx.Exec(
			"INSERT INTO images(breed_id, src, alt, credit, url, position) VALUES($1, $2, $3, $4, $5, $6)",
			b.ID, pic.Src, pic.Alt, pic.Credit, pic.URL, i,
		); err != nil {
			return err
		}
	}

	return nil
}

func (a *App) breeds() ([]Breed, error) {
	rows, err := a.db.Query(`
		SELECT id, name, country_code, classification, size, coat,
		       lifespan_min, lifespan_max, weight_min, weight_max,
		       energy, affection, grooming, summary, history, care, health
		FROM breeds
		ORDER BY LOWER(name), name`,
	)
	if err != nil {
		return nil, err
	}

	out := []Breed{}
	for rows.Next() {
		var b Breed
		err = rows.Scan(
			&b.ID, &b.Name, &b.CountryCode, &b.Classification, &b.Size, &b.Coat,
			&b.LifespanMin, &b.LifespanMax, &b.WeightMin, &b.WeightMax,
			&b.Energy, &b.Affection, &b.Grooming, &b.Summary, &b.History, &b.Care, &b.Health,
		)
		if err != nil {
			rows.Close()
			return nil, err
		}
		b.Images = []Picture{}
		b.Colors = []string{}
		b.Temperament = []string{}
		b.Recognition = []string{}
		b.Sources = []string{}
		out = append(out, b)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	idx := map[string]int{}
	for i, b := range out {
		idx[b.ID] = i
	}

	rows, err = a.db.Query("SELECT breed_id, kind, label FROM breed_tags ORDER BY label")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, kind, label string
		if err = rows.Scan(&id, &kind, &label); err != nil {
			rows.Close()
			return nil, err
		}
		pos, ok := idx[id]
		if !ok {
			continue
		}
		b := &out[pos]
		switch kind {
		case "color":
			b.Colors = append(b.Colors, label)
		case "temperament":
			b.Temperament = append(b.Temperament, label)
		case "recognition":
			b.Recognition = append(b.Recognition, label)
		case "source":
			b.Sources = append(b.Sources, label)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	rows, err = a.db.Query("SELECT breed_id, src, alt, credit, url FROM images ORDER BY position")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var pic Picture
		if err = rows.Scan(&id, &pic.Src, &pic.Alt, &pic.Credit, &pic.URL); err != nil {
			return nil, err
		}
		if pos, ok := idx[id]; ok {
			out[pos].Images = append(out[pos].Images, pic)
		}
	}
	return out, rows.Err()
}

func (a *App) countries() ([]Country, error) {
	rows, err := a.db.Query("SELECT code, name, region, lat, lng, description FROM countries ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Country{}
	for rows.Next() {
		var c Country
		if err = rows.Scan(&c.Code, &c.Name, &c.Region, &c.Lat, &c.Lng, &c.Description); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (a *App) classifications() ([]map[string]string, error) {
	rows, err := a.db.Query("SELECT name, description FROM classifications ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []map[string]string{}
	for rows.Next() {
		var name, desc string
		if err = rows.Scan(&name, &desc); err != nil {
			return nil, err
		}
		out = append(out, map[string]string{"name": name, "description": desc})
	}
	return out, rows.Err()
}

func stringsQuery(db *sql.DB, query string, args ...any) ([]string, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []string{}
	for rows.Next() {
		var val string
		if err = rows.Scan(&val); err != nil {
			return nil, err
		}
		out = append(out, val)
	}
	return out, rows.Err()
}
