package library

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"trace.moe-whatanime/api"
	"trace.moe-whatanime/models"
)

func SearchImage(ctx context.Context, image []byte) (*models.SceneMatch, error) {
	results, err := api.SearchScenes(ctx, image)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}

	best := results[0]
	for _, result := range results[1:] {
		if result.Similarity > best.Similarity {
			best = result
		}
	}

	title := best.Filename
	var anime struct {
		ID    int `json:"id"`
		Title struct {
			English string `json:"english"`
			Romaji  string `json:"romaji"`
			Native  string `json:"native"`
		} `json:"title"`
	}
	if err := json.Unmarshal(best.AniList, &anime); err == nil {
		switch {
		case anime.Title.English != "":
			title = anime.Title.English
		case anime.Title.Romaji != "":
			title = anime.Title.Romaji
		case anime.Title.Native != "":
			title = anime.Title.Native
		}
	} else {
		json.Unmarshal(best.AniList, &anime.ID)
	}

	episode := ""
	if best.Episode != nil {
		episode = fmt.Sprint(best.Episode)
	}
	return &models.SceneMatch{
		AniListID:         anime.ID,
		Title:             title,
		Episode:           episode,
		From:              best.From,
		To:                best.To,
		SimilarityPercent: best.Similarity * 100,
		ImageURL:          best.Image,
	}, nil
}

func SearchAnimes(animes []models.Anime, query string) []models.Anime {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return animes
	}

	var results []models.Anime
	for _, anime := range animes {
		if matchesTitle(anime, query) || matchesStudio(anime, query) {
			results = append(results, anime)
		}
	}
	return results
}

func matchesTitle(anime models.Anime, query string) bool {
	titles := []string{anime.Title.English, anime.Title.Romaji, anime.Title.Native}
	for _, title := range titles {
		if strings.Contains(strings.ToLower(title), query) {
			return true
		}
	}
	return false
}

func matchesStudio(anime models.Anime, query string) bool {
	for _, edge := range anime.Studios.Edges {
		if strings.Contains(strings.ToLower(edge.Node.Name), query) {
			return true
		}
	}
	return false
}
