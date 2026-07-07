package handlers

import (
	"net/http"
	"html/template"
)

type PageData struct{
	Result string
	Text string
	Banner string
}

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "400 Invalid Method", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
		return
	}
	Art := PageData{Result: "", Text: "", Banner: ""}

	tmpl.Execute(w, Art)

}