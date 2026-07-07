package main

import (
	"fmt"
	"net/http"
	"html/template"
	"ascii-web/ascii"
	"log"
	//"strings"

)

type Result struct{
	Art string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	//w.Header().Set("Content-Type","text/hmtl; charset-utf-8" )
	if r.URL.Path != "/" {
		http.Error(w, "404 Not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Println("Template error:", err) 
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	data := Result{Art: "",}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return 
	}
	
}

func AsciiGenerator(w http.ResponseWriter, r *http.	Request) {
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not found", http.StatusNotFound)
		return

	}
	input := r.FormValue("input")
	banner := r.FormValue("select-banner")

	

	if banner == "shadow.txt" || banner == "standard.txt"|| banner == "thinkertoy.txt" {

	loadbanner, err := ascii.LoadBanner(banner)
	if err != nil {
		fmt.Println("Loading banner Failed.")
		http.Error(w, "Banner Not Found", http.StatusNotFound)
		return
	}
	//input = strings.Join(strings.Split(input, "\\n"), " ")

	generate, err := ascii.GenerateArt(input, loadbanner)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	result := Result{Art: generate}

	tmpl.Execute(w, result)
	
	}
}



func main() {
	http.HandleFunc("/ascii-art", AsciiGenerator)
	http.HandleFunc("/", HomeHandler)

	fmt.Println("Server is Running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server failed to start :", err)
		return
	}
}