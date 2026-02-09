package main

import (
	"fmt"
	"net/http"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

func about(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Rosalind"))
}

func getTime(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format(time.RFC1123)
	w.Write([]byte(currentTime))
}

func quote(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("The Lord is my Shephard.-Psalms 23"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/about", about)
	mux.HandleFunc("/time", getTime)
	mux.HandleFunc("/quote", quote)

	fmt.Println("Starting server on :4000")
	http.ListenAndServe(":4000", mux)
}
