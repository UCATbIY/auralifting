package models

type Exercise struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Muscles []string `json:"muscles"`
	GifURL  string   `json:"gif_url"`
}
