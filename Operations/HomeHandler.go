package groupie

import (
	"net/http"
	"text/template"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	artists, err := FetchArtists()
	if err != nil {
		http.Error(w, "error ferching data ", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "error parsing file :", http.StatusInternalServerError)
	}
	err = tmpl.Execute(w, artists)
	if err != nil {
		http.Error(w, "fail to show template", http.StatusInternalServerError)
	}
}
