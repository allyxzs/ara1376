package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":13760`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "The River Serpent") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}
func TestPostRoute(t *testing.T) {
	h := handler()
	body := `{"audience_age":10,"budget_minutes":30,"stories":[{"title":"A","region":"R","minutes":5,"min_age":5,"intensity":5}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader("{}")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad post should 400, got %d", rec.Code)
	}
}
