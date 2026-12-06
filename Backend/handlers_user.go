package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	u := a.user(r)
	if u == nil {
		jsonOut(w, http.StatusOK, map[string]any{"user": nil})
		return
	}

	favorites, err := stringsQuery(a.db, "SELECT breed_id FROM favorites WHERE user_id = $1", u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	recent, err := stringsQuery(a.db, "SELECT breed_id FROM history WHERE user_id = $1 ORDER BY viewed_at DESC LIMIT 12", u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}

	rows, err := a.db.Query("SELECT id, name FROM collections WHERE user_id = $1 ORDER BY name", u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	collections := []Collection{}
	for rows.Next() {
		var c Collection
		if err = rows.Scan(&c.ID, &c.Name); err != nil {
			rows.Close()
			a.internal(w, err)
			return
		}
		collections = append(collections, c)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		a.internal(w, err)
		return
	}
	rows.Close()

	for i := range collections {
		collections[i].Breeds, err = stringsQuery(a.db, "SELECT breed_id FROM collection_breeds WHERE collection_id = $1", collections[i].ID)
		if err != nil {
			a.internal(w, err)
			return
		}
	}

	scores := []map[string]int64{}
	rows, err = a.db.Query("SELECT score, total, created_at FROM quiz_scores WHERE user_id = $1 ORDER BY id DESC LIMIT 10", u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	for rows.Next() {
		var score, total, createdAt int64
		if err = rows.Scan(&score, &total, &createdAt); err != nil {
			rows.Close()
			a.internal(w, err)
			return
		}
		scores = append(scores, map[string]int64{
			"score":     score,
			"total":     total,
			"createdAt": createdAt,
		})
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		a.internal(w, err)
		return
	}
	rows.Close()

	jsonOut(w, http.StatusOK, map[string]any{
		"user":        u,
		"favorites":   favorites,
		"recent":      recent,
		"collections": collections,
		"scores":      scores,
	})
}

func (a *App) updateMe(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	var payload struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &payload) {
		return
	}
	payload.Name = strings.TrimSpace(payload.Name)
	if containsSQLComment(payload.Name) {
		problem(w, http.StatusBadRequest, "Display name must not contain SQL comment sequences (--, /*, */).")
		return
	}
	if len(payload.Name) < 2 || len(payload.Name) > 80 {
		problem(w, http.StatusBadRequest, "Name must contain 2–80 characters.")
		return
	}
	if _, err := a.db.Exec("UPDATE users SET name = $1 WHERE id = $2", payload.Name, u.ID); err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) favorite(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	query := "INSERT INTO favorites(user_id, breed_id) VALUES($1, $2) ON CONFLICT (user_id, breed_id) DO NOTHING"
	if r.Method == http.MethodDelete {
		query = "DELETE FROM favorites WHERE user_id = $1 AND breed_id = $2"
	}
	if _, err := a.db.Exec(query, u.ID, r.PathValue("id")); err != nil {
		if isPgErrorCode(err, "23503") {
			problem(w, http.StatusNotFound, "Breed not found.")
			return
		}
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) history(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	_, err := a.db.Exec(
		`INSERT INTO history(user_id, breed_id, viewed_at)
		 VALUES($1, $2, $3)
		 ON CONFLICT (user_id, breed_id) DO UPDATE SET viewed_at = EXCLUDED.viewed_at`,
		u.ID, r.PathValue("id"), time.Now().UnixNano(),
	)
	if err != nil {
		if isPgErrorCode(err, "23503") {
			problem(w, http.StatusNotFound, "Breed not found.")
			return
		}
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) collectionCreate(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	var payload struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &payload) {
		return
	}
	payload.Name = strings.TrimSpace(payload.Name)
	if containsSQLComment(payload.Name) {
		problem(w, http.StatusBadRequest, "Collection name must not contain SQL comment sequences.")
		return
	}
	if len(payload.Name) < 1 || len(payload.Name) > 60 {
		problem(w, http.StatusBadRequest, "Collection name must contain 1–60 characters.")
		return
	}
	var id int64
	err := a.db.QueryRow(
		"INSERT INTO collections(user_id, name) VALUES($1, $2) RETURNING id",
		u.ID, payload.Name,
	).Scan(&id)
	if err != nil {
		if isPgErrorCode(err, "23505") {
			problem(w, http.StatusConflict, "A collection with that name already exists.")
			return
		}
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusCreated, map[string]int64{"id": id})
}

func (a *App) collectionDelete(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	collID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		problem(w, http.StatusNotFound, "Collection not found.")
		return
	}
	res, err := a.db.Exec("DELETE FROM collections WHERE id = $1 AND user_id = $2", collID, u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		problem(w, http.StatusNotFound, "Collection not found.")
		return
	}
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) collectionBreed(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, false)
	if u == nil {
		return
	}
	collID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		problem(w, http.StatusNotFound, "Collection not found.")
		return
	}
	var id int64
	if a.db.QueryRow("SELECT id FROM collections WHERE id = $1 AND user_id = $2", collID, u.ID).Scan(&id) != nil {
		problem(w, http.StatusNotFound, "Collection not found.")
		return
	}
	query := "INSERT INTO collection_breeds(collection_id, breed_id) VALUES($1, $2) ON CONFLICT (collection_id, breed_id) DO NOTHING"
	if r.Method == http.MethodDelete {
		query = "DELETE FROM collection_breeds WHERE collection_id = $1 AND breed_id = $2"
	}
	if _, err := a.db.Exec(query, id, r.PathValue("breed")); err != nil {
		if isPgErrorCode(err, "23503") {
			problem(w, http.StatusNotFound, "Breed not found.")
			return
		}
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}
