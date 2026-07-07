package main

import (
	"fmt"
	"log"
	"net/http"
)

func Homehandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	fmt.Fprint(w, `<!DOCTYPE html> <body>
		<h1>Ascii-Art-Generator</h1>
		<form action="/ascii-art" method="post">
		<textarea name="input"></textarea>
		<input type="radio" name="banner" value="standard" checked>
		<label>standard</label>
		<input type="radio" name="banner" value="shadow" >
		<label>shadow</label>
		<input type="radio" name="banner" value="thinkertoy" >
		<label>thinkertoy</label>
		<button type="submit"> Generate </button>
		</form>
		</body> </html>`)
}

func Asciihandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	input := r.FormValue("input")
	banner := r.FormValue("banner")

	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "404 Banner  Not Found", http.StatusNotFound)
		return
	}
	bannervalue := fmt.Sprintf("%s.txt",banner)

	if input == "" || banner =="" {
		http.Error(w, "400 empty file ", http.StatusBadRequest)
		return
	}

	fmt.Println(input)
	fmt.Println(bannervalue)

}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", Homehandler)
	mux.HandleFunc("/ascii-art", Asciihandler)

	fmt.Println("server started to listen on port http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
