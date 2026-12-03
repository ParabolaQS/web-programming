package main

import (
	"net/http"
	"slices"
	"strings"
)

func (a *App) catalog(w http.ResponseWriter, r *http.Request) {
	breeds, err := a.breeds()
	if err != nil {
		a.internal(w, err)
		return
	}
	countries, err := a.countries()
	if err != nil {
		a.internal(w, err)
		return
	}
	classifications, err := a.classifications()
	if err != nil {
		a.internal(w, err)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{
		"breeds":          breeds,
		"countries":       countries,
		"classifications": classifications,
	})
}

func (a *App) listBreeds(w http.ResponseWriter, r *http.Request) {
	breeds, err := a.breeds()
	if err != nil {
		a.internal(w, err)
		return
	}
	countryList, err := a.countries()
	if err != nil {
		a.internal(w, err)
		return
	}

	countries := map[string]Country{}
	for _, c := range countryList {
		countries[c.Code] = c
	}

	out := []Breed{}
	q := r.URL.Query()
	search := strings.ToLower(q.Get("q"))
	for _, b := range breeds {
		country := countries[b.CountryCode]
		haystack := strings.ToLower(b.Name + " " + country.Name + " " + country.Region + " " + b.Summary)
		if search != "" && !strings.Contains(haystack, search) {
			continue
		}
		if q.Get("country") != "" && q.Get("country") != b.CountryCode {
			continue
		}
		if q.Get("region") != "" && q.Get("region") != country.Region {
			continue
		}
		if q.Get("classification") != "" && q.Get("classification") != b.Classification {
			continue
		}
		if q.Get("size") != "" && q.Get("size") != b.Size {
			continue
		}
		if q.Get("coat") != "" && q.Get("coat") != b.Coat {
			continue
		}
		if q.Get("color") != "" && !slices.Contains(b.Colors, q.Get("color")) {
			continue
		}
		if q.Get("temperament") != "" && !slices.Contains(b.Temperament, q.Get("temperament")) {
			continue
		}
		out = append(out, b)
	}
	jsonOut(w, http.StatusOK, out)
}

func (a *App) getBreed(w http.ResponseWriter, r *http.Request) {
	breeds, err := a.breeds()
	if err != nil {
		a.internal(w, err)
		return
	}
	id := r.PathValue("id")
	for _, b := range breeds {
		if b.ID == id {
			jsonOut(w, http.StatusOK, b)
			return
		}
	}
	problem(w, http.StatusNotFound, "Breed not found.")
}

func (a *App) stats(w http.ResponseWriter, r *http.Request) {
	breeds, err := a.breeds()
	if err != nil {
		a.internal(w, err)
		return
	}
	countries := map[string]int{}
	classes := map[string]int{}
	coats := map[string]int{}
	for _, b := range breeds {
		countries[b.CountryCode]++
		classes[b.Classification]++
		coats[b.Coat]++
	}
	jsonOut(w, http.StatusOK, map[string]any{
		"breeds":           len(breeds),
		"countries":        len(countries),
		"byCountry":        countries,
		"byClassification": classes,
		"byCoat":           coats,
	})
}
