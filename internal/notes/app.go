package notes

import (
	"embed"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tesserix/shipfold/internal/server"
)

//go:embed web
var assets embed.FS

const cookieName = "__Host-shipfold-notes"

func Handler(db *pgxpool.Pool) http.Handler {
	r, api := server.Router(db, assets, cookieName, "SELECT body FROM notes LIMIT 0")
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


func unavailable(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Notes are temporarily unavailable."})
}
