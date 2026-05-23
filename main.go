package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Id    int
	Name  string
	Age   int
	Email string
}

var users = []User{
	{
		Id:    1,
		Name:  "Alice",
		Age:   30,
		Email: "alice@example.com",
	},
	{
		Id:    2,
		Name:  "Bob",
		Age:   25,
		Email: "bob@example.com",
	},
	{
		Id:    3,
		Name:  "Charlie",
		Age:   35,
		Email: "charlie@example.com",
	},
}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", rootHandler)
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /users", getUsersHandler)

	fmt.Println("Server running on port 8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Server error", err)
	}

}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to go server!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is up and healthy")
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := json.Marshal(users)
	if err != nil {
		http.Error(w, "Error encoding users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(users)
}
