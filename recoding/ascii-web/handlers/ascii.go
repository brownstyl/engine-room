package handlers

import (
	"net/http"
	"ascii-web/ascii"
	"html/template"
	
)


func HandleAscii(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ascii-art" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	input := r.FormValue("input")
	banner := r.FormValue("banner-selector")

	if input == "" {
			http.Error(w, "Input cannot be empty", http.StatusBadRequest)
			return
	}

		loadbanner, err := ascii.LoadBanner(banner)

	if err != nil {
		http.Error(w, "Could not load bannner", http.StatusNotFound)
		return
	}

	result := ascii.GenerateArt(input, loadbanner)
	

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	Art := PageData{Result: result, Text: input, Banner: banner}

	tmpl.Execute(w, Art)


}