package main

import (
	"fmt"
	"net/http"
	"ascii-web/handlers"
)

func main() {
	http.HandleFunc("/", handlers.HandleHome)
	http.HandleFunc("/ascii-art", handlers.HandleAscii)
	http.HandleFunc("/asciiswitch", handlers.HandleSwitch)

	fmt.Println("server started at port http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("internal error: server refused to start.", err)
		return 
	}
}