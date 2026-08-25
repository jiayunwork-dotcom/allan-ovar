package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	handleHealth(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestCurveEndpoint(t *testing.T) {
	body := `{"name":"test","kind":"fractional-frequency","tau0_seconds":1.0,"data":[1e-11,2e-11,-1e-11,3e-11,0,1.5e-11,-2e-11,1e-11,0.5e-11,-0.5e-11,2e-11,1e-11,-1e-11,0,1e-11,3e-11]}`
	req := httptest.NewRequest(http.MethodPost, "/api/curve", strings.NewReader(body))
	w := httptest.NewRecorder()
	handleCurve(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "points") {
		t.Fatalf("expected points in response, got %s", w.Body.String())
	}
}

func TestCurveInvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/curve", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()
	handleCurve(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCurveMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/curve", nil)
	w := httptest.NewRecorder()
	handleCurve(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}

func TestIdentifyEndpoint(t *testing.T) {
	body := `{"name":"test","kind":"fractional-frequency","tau0_seconds":1.0,"data":[1e-11,2e-11,-1e-11,3e-11,0,1.5e-11,-2e-11,1e-11,0.5e-11,-0.5e-11,2e-11,1e-11,-1e-11,0,1e-11,3e-11]}`
	req := httptest.NewRequest(http.MethodPost, "/api/identify", strings.NewReader(body))
	w := httptest.NewRecorder()
	handleIdentify(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}
