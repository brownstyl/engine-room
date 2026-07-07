package main

import (
	"fmt"
	"log"
	"net/http"
)

func Handlerfunc(w http.ResponseWriter, r *http.Request) {

	http.FileServer(http.Dir("./html")).ServeHTTP(w, r)
}

func main() {
	http.HandleFunc("/", Handlerfunc)
	fmt.Println("your programme is running on localhost:3030")
	if err := http.ListenAndServe(":3030", nil); err != nil {
		log.Fatal(err)
	}
}
