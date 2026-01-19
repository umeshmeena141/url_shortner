package server

import (
	"fmt"
	"net/http"
)

func CreateServer() {
	fmt.Println("Starting URL Shortener Server at port 8080")
	http.HandleFunc("/create", ShortnerHandler)
	http.HandleFunc("/", RedirectHandler)
	http.ListenAndServe(":8080", nil)
}
