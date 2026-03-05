package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sunny-rout/url-shortner/go/store"
	"github.com/sunny-rout/url-shortner/go/utils"
)

var db = store.NewMemoryStore()

func main() {

	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/", redirectHandler)
	http.ListenAndServe(":8080", nil)
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	shortCode := utils.GenerateShortCode(body.URL)
	db.Save(shortCode, body.URL)

	json.NewEncoder(w).Encode(map[string]string{
		"short_url": "http://localhost:8080/" + shortCode,
	})
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/")

	if url, ok := db.Get(shortCode); ok {
		http.Redirect(w, r, url, http.StatusMovedPermanently)
		return
	}
	http.NotFound(w, r)
}
