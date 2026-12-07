package library

import "trace.moe-whatanime/models"

var PerPageOptions = []int{10, 20, 30}

type Page struct {
	Items      []models.Anime
	Current    int
	TotalPages int
	PerPage    int
	Total      int
}

func ParsePerPage(value int) int {
	for _, option := range PerPageOptions {
		if value == option {
			return value
		}
	}
	return PerPageOptions[0]
}

func Paginate(animes []models.Anime, page, perPage int) Page {
	total := len(animes)
	totalPages := (total + perPage - 1) / perPage
	if totalPages == 0 {
		totalPages = 1
	}

	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * perPage
	end := start + perPage
	if end > total {
		end = total
	}

	return Page{
		Items:      animes[start:end],
		Current:    page,
		TotalPages: totalPages,
		PerPage:    perPage,
		Total:      total,
	}
}
