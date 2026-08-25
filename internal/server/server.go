package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"allan-ovar/internal/frac"
	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/curve", handleCurve)
	mux.HandleFunc("/api/identify", handleIdentify)
	mux.HandleFunc("/health", handleHealth)
	return http.ListenAndServe(cfg.Addr, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func handleCurve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read body: %v", err))
		return
	}
	s, err := frac.LoadReader(bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("parse: %v", err))
		return
	}
	freq, err := s.Frequencies()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("frequencies: %v", err))
		return
	}
	curve, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("curve: %v", err))
		return
	}
	id, err := noiseid.Identify(curve)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("identify: %v", err))
		return
	}
	type point struct {
		Tau   float64 `json:"tau"`
		Sigma float64 `json:"sigma_y"`
		Label string  `json:"label"`
	}
	points := make([]point, len(curve.Points))
	for i, p := range curve.Points {
		points[i] = point{Tau: p.Tau, Sigma: p.Sigma}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":     s.Name,
		"points":   points,
		"segments": id.Summary(),
	})
}

func handleIdentify(w http.ResponseWriter, r *http.Request) {
	if err := abortIdentifyContext(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read body: %v", err))
		return
	}
	s, err := frac.LoadReader(bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("parse: %v", err))
		return
	}
	freq, err := s.Frequencies()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("frequencies: %v", err))
		return
	}
	curve, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("curve: %v", err))
		return
	}
	id, err := noiseid.Identify(curve)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("identify: %v", err))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":      s.Name,
		"too_short": id.TooShort,
		"segments":  id.Summary(),
	})
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
