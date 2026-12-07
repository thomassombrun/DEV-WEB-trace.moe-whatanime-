package library

import (
	"sync"

	"trace.moe-whatanime/api"
	"trace.moe-whatanime/models"
)

var licences = []string{"naruto", "one piece", "dragon ball", "gundam", "pokemon"}

var (
	collectionCache []models.Anime
	collectionMutex sync.Mutex
)

func GetCollection() ([]models.Anime, error) {
	collectionMutex.Lock()
	defer collectionMutex.Unlock()

	if collectionCache != nil {
		return collectionCache, nil
	}

	seen := make(map[int]bool)
	var animes []models.Anime

	for _, licence := range licences {
		results, err := api.GetAnilist(licence)
		if err != nil {
			return nil, err
		}

		for _, result := range results {
			anime := result.Anilist
			if anime.ID == 0 || seen[anime.ID] {
				continue
			}
			seen[anime.ID] = true
			animes = append(animes, anime)
		}
	}
	collectionCache = animes
	return animes, nil
}

func FindAnime(id int) (models.Anime, bool, error) {
	animes, err := GetCollection()
	if err != nil {
		return models.Anime{}, false, err
	}
	for _, anime := range animes {
		if anime.ID == id {
			return anime, true, nil
		}
	}
	return models.Anime{}, false, nil
}
