package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"trace.moe-whatanime/library"
	"trace.moe-whatanime/models"
)

type DetailData struct {
	Anime models.Anime
	Error string
}

func Detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		NotFound(w, r)
		return
	}

	anime, found, err := library.FindAnime(id)
	if err != nil {
		fmt.Println("Erreur détail :", err)
		renderPage(w, "detail.html", http.StatusBadGateway, DetailData{Error: "Impossible de charger cet anime pour le moment."})
		return
	}
	if !found {
		NotFound(w, r)
		return
	}

	renderPage(w, "detail.html", http.StatusOK, DetailData{Anime: anime})
}
