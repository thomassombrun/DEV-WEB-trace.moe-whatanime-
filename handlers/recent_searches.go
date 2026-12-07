package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"trace.moe-whatanime/models"
)

const (
	recentSearchesCookie = "datadex_recent_searches"
	recentSearchesLimit  = 5
)

type recentSearch struct {
	Title   string  `json:"title"`
	Episode string  `json:"episode,omitempty"`
	From    float64 `json:"from"`
}

func (search recentSearch) SceneTime() string {
	seconds := strconv.FormatFloat(search.From, 'f', 1, 64)
	return strings.Replace(strings.TrimSuffix(seconds, ".0"), ".", ",", 1)
}

func readRecentSearches(r *http.Request) []recentSearch {
	cookie, err := r.Cookie(recentSearchesCookie)
	if err != nil {
		return nil
	}
	data, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return nil
	}
	var searches []recentSearch
	if err := json.Unmarshal(data, &searches); err != nil {
		return nil
	}
	searches = slices.DeleteFunc(searches, func(search recentSearch) bool {
		return strings.TrimSpace(search.Title) == ""
	})
	return searches[:min(len(searches), recentSearchesLimit)]
}

func saveRecentSearch(w http.ResponseWriter, r *http.Request, result *models.SceneMatch) {
	title := strings.TrimSpace(result.Title)
	if title == "" {
		return
	}

	current := recentSearch{Title: title, Episode: result.Episode, From: result.From}
	previous := slices.DeleteFunc(readRecentSearches(r), func(search recentSearch) bool {
		return search == current
	})
	searches := append([]recentSearch{current}, previous...)
	searches = searches[:min(len(searches), recentSearchesLimit)]

	cookie := http.Cookie{
		Name:     recentSearchesCookie,
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	}
	for len(searches) > 0 {
		data, err := json.Marshal(searches)
		if err != nil {
			return
		}
		cookie.Value = base64.RawURLEncoding.EncodeToString(data)
		if len(cookie.String()) <= 4096 {
			http.SetCookie(w, &cookie)
			return
		}
		searches = searches[:len(searches)-1]
	}
}
