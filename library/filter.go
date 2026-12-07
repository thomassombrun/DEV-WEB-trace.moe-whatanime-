package library

import (
	"sort"

	"trace.moe-whatanime/models"
)

type Filters struct {
	Genre  string
	Format string
	Year   int
}

type FilterOptions struct {
	Genres  []string
	Formats []string
	Years   []int
}

func ApplyFilters(animes []models.Anime, f Filters) []models.Anime {
	var results []models.Anime
	for _, anime := range animes {
		if f.Genre != "" && !hasGenre(anime, f.Genre) {
			continue
		}
		if f.Format != "" && anime.Format != f.Format {
			continue
		}
		if f.Year != 0 && anime.SeasonYear != f.Year {
			continue
		}
		results = append(results, anime)
	}
	return results
}

func hasGenre(anime models.Anime, genre string) bool {
	for _, g := range anime.Genres {
		if g == genre {
			return true
		}
	}
	return false
}

func GetFilterOptions(animes []models.Anime) FilterOptions {
	genres := make(map[string]bool)
	formats := make(map[string]bool)
	years := make(map[int]bool)

	for _, anime := range animes {
		for _, g := range anime.Genres {
			genres[g] = true
		}
		if anime.Format != "" {
			formats[anime.Format] = true
		}
		if anime.SeasonYear != 0 {
			years[anime.SeasonYear] = true
		}
	}

	var options FilterOptions
	for g := range genres {
		options.Genres = append(options.Genres, g)
	}
	for f := range formats {
		options.Formats = append(options.Formats, f)
	}
	for y := range years {
		options.Years = append(options.Years, y)
	}

	sort.Strings(options.Genres)
	sort.Strings(options.Formats)
	sort.Sort(sort.Reverse(sort.IntSlice(options.Years)))
	return options
}
