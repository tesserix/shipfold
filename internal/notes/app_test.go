package notes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNotes(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("provide a disposable migrated PostgreSQL database")
	}
	connect := func() *pgxpool.Pool {
		db, err := pgxpool.New(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(db.Close)
		return db
	}
	db := connect()
	app := Handler(db)
	request := func(method, path, body string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "https://shipfold.tesserix.app"+path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: got %d, want %d", method, path, rec.Code, want)
		}
		return rec
	}
	request("GET", "/ready", "", nil, 200)
	page := request("GET", "/", "", nil, 200)
	if !strings.Contains(page.Body.String(), "Shipfold") {
		t.Fatal("missing starter page")
	}
	first := request("GET", "/api/notes", "", nil, 200)
	cookies := first.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Domain != "" || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("expected secure browser session")
	}
	session := cookies[0]
	request("POST", "/api/notes", `{"text":"hello"}`, nil, 401)
	request("POST", "/api/notes", `{"text":"   "}`, session, 400)
	request("POST", "/api/notes", `{"text":"`+strings.Repeat("a", 501)+`"}`, session, 400)
	request("POST", "/api/notes", `{"text":"  first launch  "}`, session, 201)
	db.Close()
	app = Handler(connect())
	check := func(cookie *http.Cookie, want string) {
		t.Helper()
		res := request("GET", "/api/notes", "", cookie, 200)
		var got []string
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || got == nil || strings.Join(got, ",") != want {
			t.Fatalf("unexpected notes after reconnect: %s", res.Body.String())
		}
	}
	check(session, "first launch")
	check(nil, "")
}
