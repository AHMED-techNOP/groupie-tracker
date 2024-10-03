package groupie

import (
	"fmt"
	"net/http"
	"text/template"
)

type ArtistDetailPageData struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relations map[string][]string
}

func ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	// Extract artist ID from URL query parameter
	artistID := r.URL.Query().Get("id")

	artists, err := FetchArtists()
	if err != nil {
		http.Error(w, "Error fetching artists", http.StatusInternalServerError)
		return
	}
	locations, err := FetchLocations()
	if err != nil {
		http.Error(w, "Error fetching locations", http.StatusInternalServerError)
		return
	}
	dates, err := FetchDates()
	if err != nil {
		http.Error(w, "Error fetching dates", http.StatusInternalServerError)
		return
	}
	relations, err := FetchRelations()
	if err != nil {
		http.Error(w, "Error fetching relations", http.StatusInternalServerError)
		return
	}

	// Find the selected artist by ID
	var selectedArtist Artist
	for _, artist := range artists {
		if fmt.Sprintf("%d", artist.ID) == artistID {
			selectedArtist = artist
			break
		}
	}

	// If no artist is found
	if selectedArtist.ID == 0 {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}

	// Find the corresponding locations for this artist
	var artistLocations []string
	for _, loc := range locations {
		if loc.ID == selectedArtist.ID {
			artistLocations = loc.Locations
			break
		}
	}

	// Find the corresponding dates for this artist
	var artistDates []string
	for _, date := range dates {
		if date.ID == selectedArtist.ID {
			artistDates = date.Dates
			break
		}
	}

	// Find the corresponding relations (dates and locations) for this artist
	var artistRelations map[string][]string
	for _, relation := range relations {
		if relation.ID == selectedArtist.ID {
			artistRelations = relation.Relations
			break
		}
	}

	// Prepare the data to pass to the template
	data := ArtistDetailPageData{
		Artist:    selectedArtist,
		Locations: artistLocations,
		Dates:     artistDates,
		Relations: artistRelations,
	}

	// Parse and render the artist details template
	tmpl, err := template.ParseFiles("templates/artist_detail.html")
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}
