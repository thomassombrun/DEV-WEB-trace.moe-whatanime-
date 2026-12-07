package models

type SceneMatch struct {
	AniListID         int
	Title             string
	Episode           string
	From              float64
	To                float64
	SimilarityPercent float64
	ImageURL          string
}

type AnilistResult struct {
	ID      int   `json:"id"`
	Anilist Anime `json:"anilist"`
}

type Anime struct {
	ID         int        `json:"id"`
	Title      AnimeTitle `json:"title"`
	Format     string     `json:"format"`
	Genres     []string   `json:"genres"`
	Season     string     `json:"season"`
	SeasonYear int        `json:"seasonYear"`
	Status     string     `json:"status"`
	Episodes   int        `json:"episodes"`
	Duration   int        `json:"duration"`
	Synonyms   []string   `json:"synonyms"`
	SiteURL    string     `json:"siteUrl"`
	CoverImage CoverImage `json:"coverImage"`
	Studios    Studios    `json:"studios"`
}

type AnimeTitle struct {
	Romaji  string `json:"romaji"`
	English string `json:"english"`
	Native  string `json:"native"`
}

type CoverImage struct {
	Large  string `json:"large"`
	Medium string `json:"medium"`
}

type Studios struct {
	Edges []StudioEdge `json:"edges"`
}

type StudioEdge struct {
	IsMain bool   `json:"isMain"`
	Node   Studio `json:"node"`
}

type Studio struct {
	Name string `json:"name"`
}

func (a Anime) DisplayTitle() string {
	if a.Title.English != "" {
		return a.Title.English
	}
	if a.Title.Romaji != "" {
		return a.Title.Romaji
	}
	return a.Title.Native
}
