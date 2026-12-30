package console

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDrafts(t *testing.T) {
	db, err := pgxpool.New(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := Handler(db)
	call := func(method, body string, cookie *http.Cookie, want int) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, "/api/projects", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("got %d, want %d", rec.Code, want)
		}
		return rec.Result()
	}
	session := call("GET", "", nil, 200).Cookies()[0]
	const draft = `{"name":"My first app","key":"b3d02ba4-d061-41f0-ab3d-32db2899e6ef"}`
	call("POST", draft, nil, 401)
	call("POST", strings.Replace(draft, "My first app", " ", 1), session, 400)
	call("POST", draft, session, 201)
	call("POST", draft, session, 200)
	call("POST", strings.Replace(draft, "My first app", "Changed", 1), session, 409)
	app = Handler(db)
	var items []project
	if err := json.NewDecoder(call("GET", "", session, 200).Body).Decode(&items); err != nil ||
		len(items) != 1 || items[0].Name != "My first app" || !strings.HasPrefix(items[0].Slug, "notes-") {
		t.Fatalf("incorrect saved projects: %v", items)
	}
	if err := json.NewDecoder(call("GET", "", nil, 200).Body).Decode(&items); err != nil || len(items) != 0 {
		t.Fatal("another session can see saved projects")
	}
}
