package http

import (
	"log"
	"net/http"
	"playlist-search/backend/internal/application"
	"playlist-search/backend/internal/platform"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const sessionCookie = "ps_session"

type Handler struct {
	auth      *application.AuthService
	playlist  *application.PlaylistService
	search    *application.SearchService
	oauth     *oauth2.Config
	cfg       platform.Config
}

func NewHandler(
	auth *application.AuthService,
	playlist *application.PlaylistService,
	search *application.SearchService,
	cfg platform.Config,
) *Handler {
	o := &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/youtube.readonly"},
		Endpoint:     google.Endpoint,
	}
	return &Handler{auth: auth, playlist: playlist, search: search, oauth: o, cfg: cfg}
}

func (h *Handler) Register(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.GET("/auth/login", h.Login)
	r.GET("/auth/callback", h.Callback)
	r.POST("/auth/logout", h.Logout)
	r.GET("/playlists", h.RequireAuth(), h.Playlists)
	r.GET("/playlists/:id/videos", h.RequireAuth(), h.PlaylistVideos)
	r.GET("/search", h.RequireAuth(), h.Search)
}

func (h *Handler) Login(c *gin.Context) {
	url := h.oauth.AuthCodeURL(h.cfg.GoogleOAuthStateKey, oauth2.AccessTypeOffline)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *Handler) Callback(c *gin.Context) {
	state := c.Query("state")
	if state != h.cfg.GoogleOAuthStateKey {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}

	code := c.Query("code")
	tok, err := h.oauth.Exchange(c, code)
	if err != nil {
		log.Printf("oauth exchange error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "oauth callback failed"})
		return
	}

	sessionID, err := h.auth.NewSessionID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create session"})
		return
	}

	h.auth.SaveToken(sessionID, tok.AccessToken)
	c.SetCookie(sessionCookie, sessionID, 86400, "/", "", false, true)
	c.Redirect(http.StatusTemporaryRedirect, h.cfg.FrontendURL)
}

func (h *Handler) Logout(c *gin.Context) {
	sessionID, _ := c.Cookie(sessionCookie)
	if sessionID != "" {
		h.auth.Logout(sessionID)
	}
	c.SetCookie(sessionCookie, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie(sessionCookie)
		if err != nil || sessionID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if _, err := h.auth.SessionToken(sessionID); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("sessionID", sessionID)
		c.Next()
	}
}

func (h *Handler) Playlists(c *gin.Context) {
	token, ok := h.sessionToken(c)
	if !ok {
		return
	}
	items, err := h.playlist.GetPlaylists(token)
	if err != nil {
		log.Printf("get playlists error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch playlists"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) PlaylistVideos(c *gin.Context) {
	token, ok := h.sessionToken(c)
	if !ok {
		return
	}
	sessionID := c.GetString("sessionID")
	playlistID := c.Param("id")
	playlistName := c.Query("name")
	videos, err := h.playlist.GetPlaylistVideos(sessionID, token, playlistID, playlistName)
	if err != nil {
		log.Printf("get playlist videos error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch playlist videos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": videos})
}

func (h *Handler) Search(c *gin.Context) {
	token, ok := h.sessionToken(c)
	if !ok {
		return
	}
	sessionID := c.GetString("sessionID")
	if err := h.playlist.EnsureIndexed(sessionID, token); err != nil {
		log.Printf("ensure index error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to build search index"})
		return
	}
	q := c.Query("q")
	result := h.search.Search(sessionID, q)
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) sessionToken(c *gin.Context) (string, bool) {
	sessionID := c.GetString("sessionID")
	token, err := h.auth.SessionToken(sessionID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return "", false
	}
	return token, true
}
