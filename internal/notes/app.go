package notes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed web
var assets embed.FS

const cookieName = "__Host-shipfold-notes"

func Handler(db *pgxpool.Pool) http.Handler {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Header("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(c.Request.Context(), 4*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})
	web := http.FS(assets)
	r.GET("/", func(c *gin.Context) { c.FileFromFS("/web/", web) })
	r.StaticFileFS("/app.js", "web/app.js", web)
	r.StaticFileFS("/style.css", "web/style.css", web)
	r.GET("/ready", func(c *gin.Context) {
		if _, err := db.Exec(c.Request.Context(), "SELECT body FROM notes LIMIT 0"); err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})
	api := r.Group("/api", session)
	api.GET("/notes", func(c *gin.Context) {
		rows, err := db.Query(c.Request.Context(),
			"SELECT body FROM notes WHERE owner_hash=$1 ORDER BY id DESC LIMIT 20", c.MustGet("owner"))
		if err != nil {
			unavailable(c)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			unavailable(c)
			return
		}
		c.JSON(http.StatusOK, items)
	})
	api.POST("/notes", func(c *gin.Context) {
		var input struct {
			Text string `json:"text"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
		if c.ContentType() != "application/json" || c.ShouldBindJSON(&input) != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Expected a JSON note."})
			return
		}
		body := strings.TrimSpace(input.Text)
		if body == "" || strings.ContainsRune(body, 0) || utf8.RuneCountInString(body) > 500 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Use 1 to 500 characters."})
			return
		}
		if _, err := db.Exec(c.Request.Context(),
			"INSERT INTO notes (owner_hash, body) VALUES ($1, $2)", c.MustGet("owner"), body); err != nil {
			unavailable(c)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"text": body})
	})
	return r
}

func session(c *gin.Context) {
	value, err := c.Cookie(cookieName)
	key, decodeErr := base64.RawURLEncoding.DecodeString(value)
	if err != nil || decodeErr != nil || len(key) != 32 {
		if c.Request.Method != http.MethodGet {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		key = make([]byte, 32)
		rand.Read(key)
		http.SetCookie(c.Writer, &http.Cookie{
			Name: cookieName, Value: base64.RawURLEncoding.EncodeToString(key),
			Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 30 * 86400,
		})
	}
	hash := sha256.Sum256(key)
	c.Set("owner", hash[:])
}

func unavailable(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Notes are temporarily unavailable."})
}
