package main

import (
	"fmt"
	"log"
	"net/http"
)

func Handlereq(w http.ResponseWriter, r *http.Request) {
	http.FileServer(http.Dir("../html")).ServeHTTP(w, r)

	fmt.Fprintf(w, "come home now bro somthing's here for you to come take a good look at.")
}

func main() {
	http.HandleFunc("/", Handlereq)
	fmt.Println("your programme is active an running @ http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
