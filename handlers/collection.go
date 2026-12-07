package handlers

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"trace.moe-whatanime/library"
	"trace.moe-whatanime/models"
)

type PageLink struct {
	Number  int
	URL     string
	Current bool
}

type CollectionData struct {
	Animes         []models.Anime
	Query          string
	Filters        library.Filters
	Options        library.FilterOptions
	Page           library.Page
	PerPageOptions []int
	PageLinks      []PageLink
	PrevURL        string
	NextURL        string
	Error          string
}

func Collection(w http.ResponseWriter, r *http.Request) {
	data := CollectionData{PerPageOptions: library.PerPageOptions}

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

	limit, _ := strconv.Atoi(params.Get("limit"))
	pageNumber, _ := strconv.Atoi(params.Get("page"))
	data.Page = library.Paginate(results, pageNumber, library.ParsePerPage(limit))
	data.Animes = data.Page.Items

	for i := 1; i <= data.Page.TotalPages; i++ {
		data.PageLinks = append(data.PageLinks, PageLink{
			Number:  i,
			URL:     pageURL(params, i),
			Current: i == data.Page.Current,
		})
	}
	if data.Page.Current > 1 {
		data.PrevURL = pageURL(params, data.Page.Current-1)
	}
	if data.Page.Current < data.Page.TotalPages {
		data.NextURL = pageURL(params, data.Page.Current+1)
	}

	renderPage(w, "collection.html", http.StatusOK, data)
}

func pageURL(params url.Values, page int) string {
	p := maps.Clone(params)
	p.Set("page", strconv.Itoa(page))
	return "/collection?" + p.Encode()
}
