package domain

type Playlist struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
}

type Video struct {
	ID          string `json:"id"`
	PlaylistID  string `json:"playlistId"`
	Playlist    string `json:"playlist"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
}
