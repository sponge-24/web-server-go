package main

import (
	"fmt"
	"net/http"
	"sync"
)

type User struct {
	Name string `json:"name"`
}

var userCache = make(map[int]User)

var cacheMutex sync.RWMutex

func main() {
	mux := http.NewServeMux()       // creates new request multiplexer
	mux.HandleFunc("/", handleRoot) // handles the request

	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)

	fmt.Println("Server listening to :8080")
	http.ListenAndServe(":8080", mux)

}
