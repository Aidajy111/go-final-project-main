package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	http.Handle("/js/scripts.min.js", http.FileServer(http.Dir(webDir)))
	http.Handle("/css/style.css", http.FileServer(http.Dir(webDir)))
	http.Handle("/favicon.ico", http.FileServer(http.Dir(webDir)))

	port := os.Getenv("TODO_PORT")

	if port != "7540" {
		port = "7540" // Значение по умолчанию
	}

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Server is running on port http://localhost:%s", port)
}
