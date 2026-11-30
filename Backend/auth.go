package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	emailLocalRe  = regexp.MustCompile(`^[a-z0-9._%+-]+$`)
	emailLabelRe  = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	emailTLDRe    = regexp.MustCompile(`^[a-z]{2,24}$`)
	dummyHashOnce = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")
)

func hashToken(t string) string {
	s := sha256.Sum256([]byte(t))
	return hex.EncodeToString(s[:])
}

func token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func containsSQLComment(s string) bool {
	return strings.Contains(s, "--") ||
		strings.Contains(s, "/*") ||
		strings.Contains(s, "*/") ||
		strings.ContainsRune(s, '\x00')
}

func containsUnsafeEmailChars(s string) bool {
	if containsSQLComment(s) {
		return true
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == ' ' || r == '\t' || r == ';' || r == '\'' || r == '"' || r == '\\' || r == '`' {
			return true
		}
	}
	return false
}

func validEmail(s string) bool {
	if len(s) < 5 || len(s) > 254 {
		return false
	}
	s = strings.ToLower(s)
	if containsUnsafeEmailChars(s) {
		return false
	}

	parts := strings.Split(s, "@")
	if len(parts) != 2 {
		return false
	}
	local, domain := parts[0], parts[1]

	if len(local) < 1 || len(local) > 64 ||
		strings.HasPrefix(local, ".") || strings.HasSuffix(local, ".") ||
		strings.Contains(local, "..") || !emailLocalRe.MatchString(local) {
		return false
	}

	if len(domain) < 3 || len(domain) > 253 ||
		!strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") ||
		strings.Contains(domain, "..") {
		return false
	}

	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if !emailLabelRe.MatchString(label) {
			return false
		}
	}
	if !emailTLDRe.MatchString(labels[len(labels)-1]) {
		return false
	}

	v, err := mail.ParseAddress(s)
	return err == nil && strings.EqualFold(v.Address, s)
}

func validateEmailInput(raw string) (string, string) {
	if containsSQLComment(raw) {
		return "", "Email must not contain SQL comment sequences (--, /*, */)."
	}
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", "Please enter your email address."
	}
	if containsUnsafeEmailChars(email) {
		return "", "Email contains disallowed characters."
	}
	if !validEmail(email) {
		return "", "Please enter a valid email address (for example, name@example.com)."
	}
	return email, ""
}

func validPassword(s string) bool {
	return len(s) >= 10 && len(s) <= 72 && !containsSQLComment(s)
}

func clientIP(r *http.Request) string {
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			return strings.TrimSpace(first)
		}
		return xff
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func (a *App) user(r *http.Request) *User {
	c, err := r.Cookie("felis_session")
	if err != nil {
		return nil
	}
	var u User
	err = a.db.QueryRow(
		"SELECT u.id, u.name, u.email, u.role FROM users u JOIN sessions s ON s.user_id = u.id WHERE s.token_hash = $1 AND s.expires_at > $2",
		hashToken(c.Value), time.Now().Unix(),
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	if err != nil {
		return nil
	}
	return &u
}

func (a *App) require(w http.ResponseWriter, r *http.Request, admin bool) *User {
	u := a.user(r)
	if u == nil {
		problem(w, http.StatusUnauthorized, "Please sign in to continue.")
		return nil
	}
	if admin && u.Role != "admin" {
		problem(w, http.StatusForbidden, "Administrator access is required.")
		return nil
	}
	return u
}

func (a *App) issue(w http.ResponseWriter, r *http.Request, u User) error {
	if c, err := r.Cookie("felis_session"); err == nil {
		a.db.Exec("DELETE FROM sessions WHERE token_hash = $1", hashToken(c.Value))
	}
	t := token()
	exp := time.Now().Add(7 * 24 * time.Hour)
	if _, err := a.db.Exec(
		"INSERT INTO sessions(token_hash, user_id, expires_at) VALUES($1, $2, $3)",
		hashToken(t), u.ID, exp.Unix(),
	); err != nil {
		return err
	}
	a.db.Exec("DELETE FROM sessions WHERE expires_at < $1", time.Now().Unix())

	http.SetCookie(w, &http.Cookie{
		Name:     "felis_session",
		Value:    t,
		Path:     "/",
		Expires:  exp,
		MaxAge:   604800,
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteStrictMode,
	})
	return nil
}

func (a *App) rateOK(w http.ResponseWriter, r *http.Request) bool {
	host := clientIP(r)
	a.mu.Lock()
	defer a.mu.Unlock()

	now := time.Now()
	for k, v := range a.rates {
		if now.After(v.Until) {
			delete(a.rates, k)
		}
	}
	v := a.rates[host]
	if v.Until.IsZero() {
		v.Until = now.Add(5 * time.Minute)
	}
	v.Count++
	a.rates[host] = v

	if v.Count > 30 {
		w.Header().Set("Retry-After", "300")
		problem(w, http.StatusTooManyRequests, "Too many attempts. Please try again in five minutes.")
		return false
	}
	return true
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	if !a.rateOK(w, r) {
		return
	}
	var payload struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &payload) {
		return
	}

	if containsSQLComment(payload.Name) {
		problem(w, http.StatusBadRequest, "Display name must not contain SQL comment sequences (--, /*, */).")
		return
	}
	payload.Name = strings.TrimSpace(payload.Name)
	if len(payload.Name) < 2 || len(payload.Name) > 80 {
		problem(w, http.StatusBadRequest, "Display name must contain 2–80 characters.")
		return
	}

	email, emailErr := validateEmailInput(payload.Email)
	if emailErr != "" {
		problem(w, http.StatusBadRequest, emailErr)
		return
	}

	if containsSQLComment(payload.Password) {
		problem(w, http.StatusBadRequest, "Password must not contain SQL comment sequences (--, /*, */).")
		return
	}
	if !validPassword(payload.Password) {
		problem(w, http.StatusBadRequest, "Password must be 10–72 UTF-8 bytes.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		a.internal(w, err)
		return
	}

	var id int64
	err = a.db.QueryRow(
		"INSERT INTO users(name, email, password_hash, created_at) VALUES($1, $2, $3, $4) RETURNING id",
		payload.Name, email, string(hash), time.Now().Unix(),
	).Scan(&id)
	if err != nil {
		if isPgErrorCode(err, "23505") {
			problem(w, http.StatusConflict, "An account with that email already exists.")
			return
		}
		a.internal(w, err)
		return
	}

	u := User{ID: id, Name: payload.Name, Email: email, Role: "user"}
	if err = a.issue(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusCreated, u)
}

func (a *App) authenticate(w http.ResponseWriter, r *http.Request, requireAdmin bool) {
	if !a.rateOK(w, r) {
		return
	}
	var payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &payload) {
		return
	}

	email, emailErr := validateEmailInput(payload.Email)
	if emailErr != "" {
		problem(w, http.StatusBadRequest, emailErr)
		return
	}
	if containsSQLComment(payload.Password) {
		problem(w, http.StatusBadRequest, "Password must not contain SQL comment sequences (--, /*, */).")
		return
	}
	if len(payload.Password) == 0 || len(payload.Password) > 72 {
		problem(w, http.StatusBadRequest, "Please enter a valid password.")
		return
	}

	var u User
	var hash string
	err := a.db.QueryRow(
		"SELECT id, name, email, role, password_hash FROM users WHERE LOWER(email) = $1",
		email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &hash)
	if err != nil {
		bcrypt.CompareHashAndPassword(dummyHashOnce, []byte(payload.Password))
		problem(w, http.StatusUnauthorized, "Email or password is incorrect.")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(payload.Password)) != nil {
		problem(w, http.StatusUnauthorized, "Email or password is incorrect.")
		return
	}
	if requireAdmin && u.Role != "admin" {
		problem(w, http.StatusForbidden, "This account does not have administrator privileges.")
		return
	}
	if err = a.issue(w, r, u); err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, u)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	a.authenticate(w, r, false)
}

func (a *App) adminLogin(w http.ResponseWriter, r *http.Request) {
	a.authenticate(w, r, true)
}

func (a *App) adminSession(w http.ResponseWriter, r *http.Request) {
	u := a.require(w, r, true)
	if u == nil {
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"user": u})
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("felis_session"); err == nil {
		a.db.Exec("DELETE FROM sessions WHERE token_hash = $1", hashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "felis_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteStrictMode,
	})
	jsonOut(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) ensureAdmin(email, password, name string) error {
	cleanEmail, emailErr := validateEmailInput(email)
	if emailErr != "" {
		return errors.New("invalid FELIS_ADMIN_EMAIL: " + emailErr)
	}
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 80 || containsSQLComment(name) {
		name = "FELIS Curator"
	}

	var id int64
	var role string
	err := a.db.QueryRow("SELECT id, role FROM users WHERE LOWER(email) = $1", cleanEmail).Scan(&id, &role)
	if err == nil {
		if role != "admin" {
			return errors.New("admin email belongs to an existing regular user; choose another email")
		}
		return nil
	}
	if !validPassword(password) {
		return errors.New("set FELIS_ADMIN_EMAIL and FELIS_ADMIN_PASSWORD (10–72 bytes, no SQL comments) to create your administrator")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = a.db.Exec(
		"INSERT INTO users(name, email, password_hash, role, created_at) VALUES($1, $2, $3, 'admin', $4)",
		name, cleanEmail, string(hash), time.Now().Unix(),
	)
	return err
}
