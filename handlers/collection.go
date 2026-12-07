package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"trace.moe-whatanime/library"
	"trace.moe-whatanime/models"
)

type CollectionData struct {
	Animes []models.Anime
	Query  string
	Error  string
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

	data.Query = strings.TrimSpace(r.URL.Query().Get("q"))
	data.Animes = library.SearchAnimes(animes, data.Query)
	renderPage(w, "collection.html", http.StatusOK, data)
}
