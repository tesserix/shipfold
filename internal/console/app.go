package console

import (
	"embed"
	"errors"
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

type project struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func Handler(db *pgxpool.Pool) http.Handler {
	r, api := server.Router(db, assets, "__Host-shipfold-console", "SELECT slug FROM project_drafts LIMIT 0")
	api.GET("/projects", func(c *gin.Context) {
		rows, err := db.Query(c.Request.Context(),
			"SELECT name, slug FROM project_drafts WHERE owner_hash=$1 ORDER BY id DESC LIMIT 20", c.MustGet("owner"))
		if err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[project])
		if err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.JSON(http.StatusOK, items)
	})
	api.POST("/projects", func(c *gin.Context) {
		var input struct {
			Name string `json:"name"`
			Key  string `json:"key" binding:"required,uuid4"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
		if c.ContentType() != "application/json" || c.ShouldBindJSON(&input) != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		input.Name = strings.TrimSpace(input.Name)
		if input.Name == "" || strings.ContainsRune(input.Name, 0) || utf8.RuneCountInString(input.Name) > 48 {
			c.Status(http.StatusBadRequest)
			return
		}
		ctx, owner := c.Request.Context(), c.MustGet("owner")
		var saved project
		status := http.StatusCreated
		err := db.QueryRow(ctx, `INSERT INTO project_drafts (owner_hash, request_key, name)
			VALUES ($1, $2::text::uuid, $3) ON CONFLICT (owner_hash, request_key) DO NOTHING
			RETURNING name, slug`, owner, input.Key, input.Name).Scan(&saved.Name, &saved.Slug)
		if errors.Is(err, pgx.ErrNoRows) {
			status = http.StatusOK
			err = db.QueryRow(ctx, `SELECT name, slug FROM project_drafts
				WHERE owner_hash=$1 AND request_key=$2::text::uuid`, owner, input.Key).Scan(&saved.Name, &saved.Slug)
		}
		if err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		if saved.Name != input.Name {
			c.Status(http.StatusConflict)
			return
		}
		c.JSON(status, saved)
	})
	return r
}
