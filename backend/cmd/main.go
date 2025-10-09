package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Basic routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "🚀 Internship Management System API is RUNNING!")
	})

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status": "healthy", "message": "Backend connected successfully!"}`)
	})

	http.HandleFunc("/api/interns", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data": [], "message": "Interns endpoint ready for development!"}`)
	})

	fmt.Println("✅ Backend server running at http://localhost:8080")
	fmt.Println("📊 Available endpoints:")
	fmt.Println("   - GET /api/health")
	fmt.Println("   - GET /api/interns")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}