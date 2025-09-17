package main

import (
	"fmt"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Service is Healthy!")
	})

	mux.HandleFunc("/predict", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Running ML inference!")
	})

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Admin access granted!")
	})

	fmt.Println("Starting server on :8082")
	http.ListenAndServe(":8082", mux)
}
