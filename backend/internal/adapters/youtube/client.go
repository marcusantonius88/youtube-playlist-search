package youtube

import (
	"context"
	"fmt"
	"playlist-search/backend/internal/domain"
	"sort"
	"strings"

	goyoutube "google.golang.org/api/youtube/v3"
	"google.golang.org/api/option"
)

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) GetPlaylists(token string) ([]domain.Playlist, error) {
	svc, err := newService(token)
	if err != nil {
		return nil, err
	}

	type playlistWithDate struct {
		playlist    domain.Playlist
		publishedAt string
	}
	all := make([]playlistWithDate, 0, 100)
	pageToken := ""
	for {
		call := svc.Playlists.List([]string{"id", "snippet"}).Mine(true).MaxResults(50)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("youtube playlists: %w", err)
		}

		for _, it := range resp.Items {
			all = append(all, playlistWithDate{
				playlist: domain.Playlist{
					ID:          it.Id,
					Title:       it.Snippet.Title,
					Description: it.Snippet.Description,
					Thumbnail:   bestThumb(it.Snippet.Thumbnails),
				},
				publishedAt: it.Snippet.PublishedAt,
			})
		}

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	sort.SliceStable(all, func(i, j int) bool {
		return all[i].publishedAt > all[j].publishedAt
	})
	playlists := make([]domain.Playlist, 0, len(all))
	for _, item := range all {
		playlists = append(playlists, item.playlist)
	}
	return playlists, nil
}

func (c *Client) GetPlaylistVideos(token, playlistID, playlistName string) ([]domain.Video, error) {
	svc, err := newService(token)
	if err != nil {
		return nil, err
	}

	videos := []domain.Video{}
	pageToken := ""
	for {
		call := svc.PlaylistItems.List([]string{"snippet"}).PlaylistId(playlistID).MaxResults(50)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("youtube playlist videos: %w", err)
		}

		pageVideos := make([]domain.Video, 0, len(resp.Items))
		videoIDs := make([]string, 0, len(resp.Items))
		for _, item := range resp.Items {
			if item.Snippet == nil || item.Snippet.ResourceId == nil {
				continue
			}
			if item.Snippet.ResourceId.Kind != "youtube#video" {
				continue
			}

			v := domain.Video{
				ID:          item.Snippet.ResourceId.VideoId,
				PlaylistID:  playlistID,
				Playlist:    playlistName,
				Title:       item.Snippet.Title,
				Description: item.Snippet.Description,
				Thumbnail:   bestThumb(item.Snippet.Thumbnails),
			}
			pageVideos = append(pageVideos, v)
			videoIDs = append(videoIDs, v.ID)
		}

		enriched, err := c.enrichVideos(svc, pageVideos, videoIDs)
		if err != nil {
			return nil, err
		}
		videos = append(videos, enriched...)

		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return videos, nil
}

func (c *Client) enrichVideos(svc *goyoutube.Service, base []domain.Video, ids []string) ([]domain.Video, error) {
	if len(base) == 0 || len(ids) == 0 {
		return base, nil
	}

	call := svc.Videos.List([]string{"snippet", "status"}).Id(strings.Join(ids, ",")).MaxResults(50)
	resp, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("youtube videos details: %w", err)
	}

	byID := make(map[string]*goyoutube.Video, len(resp.Items))
	for _, it := range resp.Items {
		byID[it.Id] = it
	}

	out := make([]domain.Video, 0, len(base))
	for _, v := range base {
		detail, ok := byID[v.ID]
		if !ok {
			continue
		}
		if detail.Status != nil && detail.Status.PrivacyStatus == "private" {
			// Skip inaccessible private entries that break UX with placeholder metadata.
			continue
		}
		if detail.Snippet != nil {
			v.Title = detail.Snippet.Title
			v.Description = detail.Snippet.Description
			if thumb := bestThumb(detail.Snippet.Thumbnails); thumb != "" {
				v.Thumbnail = thumb
			}
		}
		if strings.EqualFold(v.Title, "private video") || strings.EqualFold(v.Description, "this video is private.") {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}

func newService(token string) (*goyoutube.Service, error) {
	ctx := context.Background()
	ts := StaticTokenSource{AccessToken: token}
	return goyoutube.NewService(ctx, option.WithTokenSource(ts))
}

func bestThumb(th *goyoutube.ThumbnailDetails) string {
	if th == nil {
		return ""
	}
	if th.Maxres != nil {
		return th.Maxres.Url
	}
	if th.Standard != nil {
		return th.Standard.Url
	}
	if th.High != nil {
		return th.High.Url
	}
	if th.Medium != nil {
		return th.Medium.Url
	}
	if th.Default != nil {
		return th.Default.Url
	}
	return ""
}
