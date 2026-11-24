package main

import (
	"database/sql"
	"net/http"
	"sync"
	"time"
)

type Country struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Region      string  `json:"region"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Description string  `json:"description"`
}

type Picture struct {
	Src    string `json:"src"`
	Alt    string `json:"alt"`
	Credit string `json:"credit"`
	URL    string `json:"url"`
}

type Breed struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	CountryCode    string    `json:"countryCode"`
	Classification string    `json:"classification"`
	Size           string    `json:"size"`
	Coat           string    `json:"coat"`
	Colors         []string  `json:"colors"`
	Temperament    []string  `json:"temperament"`
	Recognition    []string  `json:"recognition"`
	Sources        []string  `json:"sources"`
	Images         []Picture `json:"images"`
	LifespanMin    int       `json:"lifespanMin"`
	LifespanMax    int       `json:"lifespanMax"`
	WeightMin      float64   `json:"weightMin"`
	WeightMax      float64   `json:"weightMax"`
	Energy         int       `json:"energy"`
	Affection      int       `json:"affection"`
	Grooming       int       `json:"grooming"`
	Summary        string    `json:"summary"`
	History        string    `json:"history"`
	Care           string    `json:"care"`
	Health         string    `json:"health"`
}

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Collection struct {
	ID     int64    `json:"id"`
	Name   string   `json:"name"`
	Breeds []string `json:"breeds"`
}

type Question struct {
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Image       string   `json:"image,omitempty"`
	Correct     int      `json:"-"`
	Explanation string   `json:"explanation,omitempty"`
}

type Attempt struct {
	Questions []Question
	Expires   time.Time
	UserID    int64
}

type rateWindow struct {
	Count int
	Until time.Time
}

type App struct {
	db       *sql.DB
	mux      *http.ServeMux
	static   string
	secure   bool
	mu       sync.Mutex
	attempts map[string]Attempt
	rates    map[string]rateWindow
}
