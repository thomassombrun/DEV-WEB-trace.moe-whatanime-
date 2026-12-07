package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"trace.moe-whatanime/library"
	"trace.moe-whatanime/models"
)

type CollectionData struct {
	Animes  []models.Anime
	Query   string
	Filters library.Filters
	Options library.FilterOptions
	Error   string
}

func Collection(w http.ResponseWriter, r *http.Request) {
	data := CollectionData{}

	animes, err := library.GetCollection()
	if err != nil {
		fmt.Println("Erreur collection :", err)
		data.Error = "Impossible de charger la collection pour le moment."
		renderPage(w, "collection.html", http.StatusBadGateway, data)
		return
	}

	params := r.URL.Query()
	data.Query = strings.TrimSpace(params.Get("q"))
	data.Filters = library.Filters{
		Genre:  params.Get("genre"),
		Format: params.Get("format"),
	}
	if year, err := strconv.Atoi(params.Get("year")); err == nil {
		data.Filters.Year = year
	}

	data.Options = library.GetFilterOptions(animes)

	results := library.SearchAnimes(animes, data.Query)
	results = library.ApplyFilters(results, data.Filters)
	data.Animes = results

	renderPage(w, "collection.html", http.StatusOK, data)
}
