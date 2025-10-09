package main

import (
	"fmt"
	"log"
	"net/http"
)

func enableCORS(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	fmt.Fprintf(w, `{"status": "healthy", "message": "Backend connected successfully!"}`)
}

func internsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(&w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	fmt.Fprintf(w, `{"data": [], "message": "Interns endpoint ready!"}`)
}

func main() {
	http.HandleFunc("/api/health", healthHandler)
	http.HandleFunc("/api/interns", internsHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(&w)
		fmt.Fprintf(w, "🚀 Internship Management System API")
	})

	fmt.Println("✅ Backend server running at http://localhost:8080")
	fmt.Println("📊 Available endpoints:")
	fmt.Println("   - GET /api/health")
	fmt.Println("   - GET /api/interns")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
