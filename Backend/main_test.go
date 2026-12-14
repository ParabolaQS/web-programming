package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func testApp(t *testing.T) *App {
	t.Helper()
	baseDSN := os.Getenv("TEST_DATABASE_URL")
	if baseDSN == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	schemaName := "test_" + token()[:12]
	adminDB, err := sql.Open("pgx", baseDSN)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("CREATE SCHEMA " + schemaName); err != nil {
		adminDB.Close()
		t.Fatalf("create test schema: %v", err)
	}

	u, err := url.Parse(baseDSN)
	if err != nil {
		adminDB.Exec("DROP SCHEMA IF EXISTS " + schemaName + " CASCADE")
		adminDB.Close()
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schemaName)
	u.RawQuery = q.Encode()

	a, err := newApp(u.String(), "../DataBase/seed.json", "")
	if err != nil {
		adminDB.Exec("DROP SCHEMA IF EXISTS " + schemaName + " CASCADE")
		adminDB.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a.db.Close()
		adminDB.Exec("DROP SCHEMA IF EXISTS " + schemaName + " CASCADE")
		adminDB.Close()
	})
	return a
}

func validationOnlyApp() *App {
	a := &App{
		mux:      http.NewServeMux(),
		attempts: map[string]Attempt{},
		rates:    map[string]rateWindow{},
	}
	a.routes()
	return a
}

func request(t *testing.T, a *App, method, path string, body any, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	r.RemoteAddr = "127.0.0.1:12345"
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	v := map[string]any{}
	json.Unmarshal(w.Body.Bytes(), &v)
	return w, v
}

func signup(t *testing.T, a *App, email string) *http.Cookie {
	t.Helper()
	w, _ := request(t, a, "POST", "/api/auth/register", map[string]string{
		"name":     "Test explorer",
		"email":    email,
		"password": "correct-horse-123",
	}, nil)
	if w.Code != 201 {
		t.Fatalf("signup %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("session cookie protections missing")
	}
	return cookies[0]
}

func TestEmailValidationAndSQLCommentRejection(t *testing.T) {
	validCases := []string{
		"alice@example.com",
		"user.name+tag@sub.domain.org",
		"admin@felis.org",
		"UPPER.Case@Example.CO",
	}
	for _, email := range validCases {
		norm, msg := validateEmailInput(email)
		if msg != "" || norm != strings.ToLower(strings.TrimSpace(email)) {
			t.Errorf("expected %q to be valid, got error %q", email, msg)
		}
	}

	invalidCases := []string{
		"",
		"not-an-email",
		"user@localhost",
		"user@domain",
		"user@.example.com",
		"user@example..com",
		".user@example.com",
		"user.@example.com",
		"user@example.c",
		"user@example.123",
		"admin'--@example.com",
		"admin@example.com--",
		"user/*comment*/@example.com",
		"user@example.com; DROP TABLE users;--",
		"user' OR '1'='1@example.com",
		"user name@example.com",
		"a--b@example.com",
	}
	for _, email := range invalidCases {
		if _, msg := validateEmailInput(email); msg == "" {
			t.Errorf("expected %q to be rejected", email)
		}
	}
}

func TestAuthEndpointsRejectSQLCommentsAndBadEmails(t *testing.T) {
	a := validationOnlyApp()

	endpoints := []string{"/api/auth/login", "/api/admin/login"}
	badPayloads := []map[string]string{
		{"email": "admin' OR 1=1 --", "password": "correct-horse-123"},
		{"email": "admin--@example.com", "password": "correct-horse-123"},
		{"email": "admin/*test*/@example.com", "password": "correct-horse-123"},
		{"email": "user@localhost", "password": "correct-horse-123"},
		{"email": "valid@example.com", "password": "pass' OR '1'='1' --"},
		{"email": "valid@example.com", "password": "pass /* comment */"},
	}

	for _, ep := range endpoints {
		for _, payload := range badPayloads {
			w, v := request(t, a, "POST", ep, payload, nil)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s with %+v: expected 400, got %d (%s)", ep, payload, w.Code, w.Body.String())
			}
			if v["error"] == "" {
				t.Errorf("%s with %+v: expected error message", ep, payload)
			}
		}
	}

	w, _ := request(t, a, "POST", "/api/auth/register", map[string]string{
		"name":     "Robert'); DROP TABLE users;--",
		"email":    "bobby@example.com",
		"password": "correct-horse-123",
	}, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("register with SQL comment in name should return 400, got %d", w.Code)
	}
}

func TestCatalogSearchAndStatistics(t *testing.T) {
	a := testApp(t)
	w, v := request(t, a, "GET", "/api/catalog", nil, nil)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if len(v["breeds"].([]any)) != 24 || len(v["countries"].([]any)) != 17 {
		t.Fatal("incorrect seed counts")
	}
	w, _ = request(t, a, "GET", "/api/breeds?q=siamese", nil, nil)
	var list []Breed
	json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 1 || list[0].ID != "siamese" {
		t.Fatal("breed search failed")
	}
	w, _ = request(t, a, "GET", "/api/breeds?country=TR", nil, nil)
	json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 2 {
		t.Fatal("country filter failed")
	}
	w, _ = request(t, a, "GET", "/api/breeds?coat=Hairless", nil, nil)
	json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 1 || list[0].ID != "sphynx" {
		t.Fatal("coat filter failed")
	}
	_, v = request(t, a, "GET", "/api/stats", nil, nil)
	if v["breeds"].(float64) != 24 || v["countries"].(float64) != 17 {
		t.Fatal("statistics do not match database")
	}
	w, _ = request(t, a, "GET", "/api/breeds/unknown", nil, nil)
	if w.Code != 404 {
		t.Fatal("missing breed must return 404")
	}
}

func TestAccountsIsolationPersistenceAndLogout(t *testing.T) {
	a := testApp(t)
	alice := signup(t, a, "alice@example.org")
	bob := signup(t, a, "bob@example.org")
	w, _ := request(t, a, "PUT", "/api/me/favorites/siamese", nil, alice)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	request(t, a, "POST", "/api/me/history/siamese", nil, alice)
	w, c := request(t, a, "POST", "/api/me/collections", map[string]string{"name": "My favorites"}, alice)
	if w.Code != 201 {
		t.Fatal(w.Body.String())
	}
	id := int64(c["id"].(float64))
	collPath := fmt.Sprintf("/api/me/collections/%d", id)

	w, _ = request(t, a, "PUT", collPath+"/breeds/siamese", nil, bob)
	if w.Code != 404 {
		t.Fatal("collection ownership not enforced")
	}
	w, _ = request(t, a, "DELETE", collPath, nil, bob)
	if w.Code != 404 {
		t.Fatal("another user deleted a collection")
	}
	w, _ = request(t, a, "PUT", collPath+"/breeds/siamese", nil, alice)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	_, m := request(t, a, "GET", "/api/me", nil, alice)
	if len(m["favorites"].([]any)) != 1 || len(m["recent"].([]any)) != 1 {
		t.Fatal("favorites/history not saved")
	}
	_, m = request(t, a, "GET", "/api/me", nil, bob)
	if len(m["favorites"].([]any)) != 0 {
		t.Fatal("favorites leaked across accounts")
	}
	request(t, a, "POST", "/api/auth/logout", nil, alice)
	w, _ = request(t, a, "PUT", "/api/me/favorites/siamese", nil, alice)
	if w.Code != 401 {
		t.Fatal("logout did not invalidate the session")
	}
	w, _ = request(t, a, "POST", "/api/auth/login", map[string]string{"email": "alice@example.org", "password": "wrong-password"}, nil)
	if w.Code != 401 {
		t.Fatal("wrong password accepted")
	}
	w, _ = request(t, a, "POST", "/api/auth/login", map[string]string{"email": "ALICE@EXAMPLE.ORG", "password": "correct-horse-123"}, nil)
	if w.Code != 200 {
		t.Fatalf("case-insensitive valid login failed: %d %s", w.Code, w.Body.String())
	}
	_, m = request(t, a, "GET", "/api/me", nil, w.Result().Cookies()[0])
	if len(m["favorites"].([]any)) != 1 {
		t.Fatal("favorites not persistent after login")
	}
}

func TestAdminLoginValidationAndCascade(t *testing.T) {
	a := testApp(t)
	regular := signup(t, a, "reader@example.org")

	// Regular user cannot sign in via admin login endpoint
	w, _ := request(t, a, "POST", "/api/admin/login", map[string]string{
		"email":    "reader@example.org",
		"password": "correct-horse-123",
	}, nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("regular user allowed on /api/admin/login: %d %s", w.Code, w.Body.String())
	}

	w, _ = request(t, a, "GET", "/api/admin/me", nil, regular)
	if w.Code != http.StatusForbidden {
		t.Fatalf("regular user allowed on /api/admin/me: %d", w.Code)
	}

	bs, err := a.breeds()
	if err != nil {
		t.Fatal(err)
	}
	b := bs[0]
	w, _ = request(t, a, "PUT", "/api/admin/breeds/"+b.ID, b, regular)
	if w.Code != 403 {
		t.Fatal("regular user can edit data")
	}

	if err = a.ensureAdmin("curator@example.org", "curator-test-password", "FELIS Curator"); err != nil {
		t.Fatal(err)
	}
	w, _ = request(t, a, "POST", "/api/admin/login", map[string]string{
		"email":    "curator@example.org",
		"password": "curator-test-password",
	}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", w.Code, w.Body.String())
	}
	admin := w.Result().Cookies()[0]

	w, _ = request(t, a, "GET", "/api/admin/me", nil, admin)
	if w.Code != http.StatusOK {
		t.Fatalf("admin session check failed: %d", w.Code)
	}

	b.ID = "test-breed"
	b.Name = "Test breed"
	b.Images = []Picture{{Src: "javascript:alert(1)", Alt: "Invalid"}}
	w, _ = request(t, a, "POST", "/api/admin/breeds", b, admin)
	if w.Code != 400 {
		t.Fatal("unsafe image URL accepted")
	}
	b.Images = []Picture{}
	w, _ = request(t, a, "POST", "/api/admin/breeds", b, admin)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	b.Name = "Updated test breed"
	w, _ = request(t, a, "PUT", "/api/admin/breeds/test-breed", b, admin)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	w, _ = request(t, a, "GET", "/api/breeds/test-breed", nil, nil)
	if !strings.Contains(w.Body.String(), "Updated test breed") {
		t.Fatal("edit not propagated")
	}
	request(t, a, "PUT", "/api/me/favorites/test-breed", nil, regular)
	w, _ = request(t, a, "DELETE", "/api/admin/countries/"+b.CountryCode, nil, admin)
	if w.Code != 409 {
		t.Fatal("foreign key protection failed")
	}
	w, _ = request(t, a, "DELETE", "/api/admin/breeds/test-breed", nil, admin)
	if w.Code != 200 {
		t.Fatal("delete failed")
	}
	_, m := request(t, a, "GET", "/api/me", nil, regular)
	if len(m["favorites"].([]any)) != 0 {
		t.Fatal("deleted breed not removed from favorites")
	}
}

func TestQuizScoringReplayAndOrigin(t *testing.T) {
	a := testApp(t)
	c := signup(t, a, "quiz@example.org")
	w, v := request(t, a, "POST", "/api/quiz", nil, c)
	if w.Code != 201 {
		t.Fatal(w.Body.String())
	}
	if strings.Contains(w.Body.String(), "correct") || strings.Contains(w.Body.String(), "explanation") {
		t.Fatal("quiz leaked answers")
	}
	id := v["id"].(string)
	attempt := a.attempts[id]
	answers := []int{}
	for _, q := range attempt.Questions {
		answers = append(answers, q.Correct)
	}
	w, _ = request(t, a, "POST", "/api/quiz/"+id+"/submit", map[string]any{"answers": []int{0}}, c)
	if w.Code != 400 {
		t.Fatal("partial quiz accepted")
	}
	w, v = request(t, a, "POST", "/api/quiz/"+id+"/submit", map[string]any{"answers": answers}, c)
	if w.Code != 200 || v["score"].(float64) != 6 {
		t.Fatal("server score wrong")
	}
	w, _ = request(t, a, "POST", "/api/quiz/"+id+"/submit", map[string]any{"answers": answers}, c)
	if w.Code != 404 {
		t.Fatal("quiz replay accepted")
	}
	_, v = request(t, a, "GET", "/api/me", nil, c)
	if len(v["scores"].([]any)) != 1 {
		t.Fatal("quiz score not saved")
	}
	r := httptest.NewRequest("POST", "/api/auth/logout", nil)
	r.Header.Set("Origin", "https://foreign.example")
	r.AddCookie(c)
	res := httptest.NewRecorder()
	a.ServeHTTP(res, r)
	if res.Code != 403 {
		t.Fatal("foreign origin mutation allowed")
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	a := testApp(t)
	a.db.Exec("DELETE FROM breeds WHERE id = 'siamese'")
	if err := a.seed("../data/seed.json"); err != nil {
		t.Fatal(err)
	}
	var count int
	a.db.QueryRow("SELECT count(*) FROM breeds WHERE id = 'siamese'").Scan(&count)
	if count != 0 {
		t.Fatal("restart resurrected deleted seed records")
	}
}
