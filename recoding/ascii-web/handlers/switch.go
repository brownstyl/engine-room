package handlers

import (
	"net/http"
	"html/template"
	"ascii-web/ascii"
)

func HandleSwitch(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/asciiswitch" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "400 Invalid Method", http.StatusNotFound)
		return
	}
	text := r.URL.Query().Get("text")
	banner := r.URL.Query().Get("banner")



	loadbanner, _ := ascii.LoadBanner(banner)
	generate := ascii.GenerateArt(text, loadbanner)



	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	Art := PageData{Result: generate, Text: text, Banner: banner}

	tmpl.Execute(w, Art)

}