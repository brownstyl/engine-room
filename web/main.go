package main

import (
	"fmt"
	"net/http"
	"os"
)

func homepage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method == http.MethodPost {

		usernameValue := r.FormValue("username")
		passwordValue := r.FormValue("password")

		file, err := os.OpenFile("output.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			http.Error(w, "Internal Server Error", 500)
			return
		}
		defer file.Close()

		logLine := fmt.Sprintf("email: %s password: %s\n", usernameValue, passwordValue)

		_, err = file.WriteString(logLine)
		if err != nil {
			http.Error(w, "Failed to write data", 500)
			return
		}

		fmt.Fprint(w, "Credentials saved successfully!")
		return
	}

	data, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "index.html not found", 404)
		return
	}
	fmt.Fprint(w, string(data))
}

func main() {
	http.HandleFunc("/", homepage)
	fmt.Println("Server is listening on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server refused to start:", err)
	}
}
