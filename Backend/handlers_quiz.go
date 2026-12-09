package main

import (
	"crypto/rand"
	"net/http"
	"slices"
	"strings"
	"time"
)

func randomN(n int) int {
	if n <= 1 {
		return 0
	}
	b := make([]byte, 4)
	rand.Read(b)
	return int(uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3])) % n
}

func makeQuestion(prompt, answer string, choices []string, img, explanation string) Question {
	opts := []string{answer}
	for _, choice := range choices {
		if !slices.Contains(opts, choice) {
			opts = append(opts, choice)
		}
		if len(opts) == 4 {
			break
		}
	}
	for i := len(opts) - 1; i > 0; i-- {
		j := randomN(i + 1)
		opts[i], opts[j] = opts[j], opts[i]
	}
	return Question{
		Prompt:      prompt,
		Options:     opts,
		Image:       img,
		Correct:     slices.Index(opts, answer),
		Explanation: explanation,
	}
}

func (a *App) quiz(w http.ResponseWriter, r *http.Request) {
	breeds, err := a.breeds()
	if err != nil {
		a.internal(w, err)
		return
	}
	if len(breeds) < 4 {
		problem(w, http.StatusBadRequest, "The quiz needs at least four breeds.")
		return
	}
	countryList, err := a.countries()
	if err != nil {
		a.internal(w, err)
		return
	}

	countryMap := map[string]string{}
	breedNames := make([]string, 0, len(breeds))
	countryNames := make([]string, 0, len(countryList))
	for _, c := range countryList {
		countryMap[c.Code] = c.Name
		countryNames = append(countryNames, c.Name)
	}
	for _, b := range breeds {
		breedNames = append(breedNames, b.Name)
	}

	for i := len(breeds) - 1; i > 0; i-- {
		j := randomN(i + 1)
		breeds[i], breeds[j] = breeds[j], breeds[i]
	}

	questions := make([]Question, 0, 6)
	for i := 0; i < 6; i++ {
		b := breeds[i%len(breeds)]
		switch i % 3 {
		case 0:
			questions = append(questions, makeQuestion(
				"Which country is associated with the "+b.Name+"?",
				countryMap[b.CountryCode],
				countryNames,
				"",
				b.Name+" is listed under "+countryMap[b.CountryCode]+" in this collection. Origins may involve more than one country.",
			))
		case 1:
			img := ""
			if len(b.Images) > 0 {
				img = b.Images[0].Src
			}
			if img != "" {
				questions = append(questions, makeQuestion("Which breed is pictured?", b.Name, breedNames, img, b.Summary))
			} else {
				questions = append(questions, makeQuestion("Which breed matches this description? "+b.Summary, b.Name, breedNames, "", b.Summary))
			}
		case 2:
			questions = append(questions, makeQuestion(
				"What coat type does the "+b.Name+" have?",
				b.Coat,
				[]string{"Short", "Long", "Medium", "Hairless"},
				"",
				b.Name+" is listed with a "+strings.ToLower(b.Coat)+" coat.",
			))
		}
	}

	id := token()
	var userID int64
	if u := a.user(r); u != nil {
		userID = u.ID
	}

	a.mu.Lock()
	for k, attempt := range a.attempts {
		if time.Now().After(attempt.Expires) {
			delete(a.attempts, k)
		}
	}
	if len(a.attempts) >= 1000 {
		a.mu.Unlock()
		problem(w, http.StatusTooManyRequests, "Please try again later.")
		return
	}
	a.attempts[id] = Attempt{
		Questions: questions,
		Expires:   time.Now().Add(30 * time.Minute),
		UserID:    userID,
	}
	a.mu.Unlock()

	public := make([]Question, len(questions))
	copy(public, questions)
	for i := range public {
		public[i].Explanation = ""
	}

	jsonOut(w, http.StatusCreated, map[string]any{
		"id":        id,
		"questions": public,
	})
}

func (a *App) quizSubmit(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Answers []int `json:"answers"`
	}
	if !decode(w, r, &payload) {
		return
	}

	a.mu.Lock()
	attempt, ok := a.attempts[r.PathValue("id")]
	if !ok || time.Now().After(attempt.Expires) {
		a.mu.Unlock()
		problem(w, http.StatusNotFound, "This quiz has expired. Start a new one.")
		return
	}
	if len(payload.Answers) != len(attempt.Questions) {
		a.mu.Unlock()
		problem(w, http.StatusBadRequest, "Answer all questions before submitting.")
		return
	}
	for i, ans := range payload.Answers {
		if ans < 0 || ans >= len(attempt.Questions[i].Options) {
			a.mu.Unlock()
			problem(w, http.StatusBadRequest, "An answer is invalid.")
			return
		}
	}
	u := a.user(r)
	if attempt.UserID != 0 && (u == nil || u.ID != attempt.UserID) {
		a.mu.Unlock()
		problem(w, http.StatusForbidden, "This quiz belongs to a different account.")
		return
	}
	delete(a.attempts, r.PathValue("id"))
	a.mu.Unlock()

	score := 0
	review := make([]map[string]any, 0, len(attempt.Questions))
	for i, q := range attempt.Questions {
		isCorrect := payload.Answers[i] == q.Correct
		if isCorrect {
			score++
		}
		review = append(review, map[string]any{
			"prompt":      q.Prompt,
			"correct":     q.Options[q.Correct],
			"answer":      q.Options[payload.Answers[i]],
			"explanation": q.Explanation,
			"isCorrect":   isCorrect,
		})
	}

	if u != nil {
		if _, err := a.db.Exec(
			"INSERT INTO quiz_scores(user_id, score, total, created_at) VALUES($1, $2, $3, $4)",
			u.ID, score, len(attempt.Questions), time.Now().Unix(),
		); err != nil {
			a.internal(w, err)
			return
		}
	}

	jsonOut(w, http.StatusOK, map[string]any{
		"score":  score,
		"total":  len(attempt.Questions),
		"review": review,
		"saved":  u != nil,
	})
}
