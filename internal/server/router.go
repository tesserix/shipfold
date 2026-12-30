package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Router(db *pgxpool.Pool, assets embed.FS, cookieName, probe string) (*gin.Engine, *gin.RouterGroup) {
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
		if _, err := db.Exec(c.Request.Context(), probe); err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})
	return r, r.Group("/api", func(c *gin.Context) { session(c, cookieName) })
}

func session(c *gin.Context, cookieName string) {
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
