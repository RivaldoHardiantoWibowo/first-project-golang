package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type CreateURLRequest struct {
	URL    string `json:"url"`
	Random int    `json:"Random"`
}

type CreateURLResponse struct {
	Random  string `json:"Random"`
	Message string `json:"message"`
	URL     string `json:"url"`
}

var urls = make(map[string]string)

func generateShortCode(length int) string {
	characters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var word string
	for i := 0; i < length; i++ {
		word += string(characters[rand.Intn(len(characters))])
	}
	return word
}

func main() {
	db, err := sql.Open(
		"pgx",
		"postgres://postgres:postgres@localhost:5432/go_url_shortener",
	)

	err = db.Ping()

	// if err != nil {
	// 	panic(err)
	// }

	fmt.Println("Connected to PostgreSQL!")

	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}

	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		request := r.URL.Path
		
		var originalURL string

		err := db.QueryRow("SELECT original_url FROM urls WHERE short_code = $1", request[1:]).Scan(&originalURL)

		if err != nil {
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}
		
		jsonResponse := map[string]string{"original_url": originalURL}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jsonResponse)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Method:", r.Method)
		fmt.Println("URL:", r.URL)
		fmt.Println("Host:", r.Host)

		fmt.Fprintln(w, "OK")
	})

	http.HandleFunc("/api/urls", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request CreateURLRequest

		err := json.NewDecoder(r.Body).Decode(&request)

		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// fmt.Println("URL:", request.URL)

		code := generateShortCode(request.Random)

		_, err = db.Exec("INSERT INTO urls (short_code, original_url) VALUES ($1,$2)", code, request.URL)

		if err != nil {
			http.Error(w, "Failed to insert URL into database", http.StatusInternalServerError)
			return
		}

		response := CreateURLResponse{
			Random:  code,
			Message: "URL shortened successfully",
			URL:     request.URL,
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(response)
	})

	fmt.Println("Starting server on http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
