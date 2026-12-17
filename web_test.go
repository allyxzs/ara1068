package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1068"`) || !strings.Contains(rec.Body.String(), `"porta":10680`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndAssess(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Airport Link") || !strings.Contains(rec.Body.String(), `"critical"`) {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"lines":[{"line":"X","crowding":9,"maintenance":1,"safety":1,"punctuality":1}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"dominant":"crowding"`) || !strings.Contains(rec.Body.String(), "add_capacity") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/assess", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET assess should 405")
	}
}
