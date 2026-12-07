package handlers

import (
	"fmt"
	"net/http"

	"trace.moe-whatanime/library"
)

func Collection(w http.ResponseWriter, r *http.Request) {
	animes, err := library.GetCollection()
	if err != nil {
		fmt.Println("Erreur :", err)
	} else {
		fmt.Println("Taille de la collection :", len(animes))
	}
	renderPage(w, "collection.html", http.StatusOK, nil)
}
