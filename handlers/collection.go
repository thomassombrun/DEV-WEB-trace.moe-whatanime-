package handlers

import (
	"fmt"
	"net/http"

	"trace.moe-whatanime/library"
	"trace.moe-whatanime/models"
)

type CollectionData struct {
	Animes []models.Anime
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

	data.Animes = animes
	renderPage(w, "collection.html", http.StatusOK, data)
}
