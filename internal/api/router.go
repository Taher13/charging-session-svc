package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Taher13/charging-session-svc/internal/store"
)

var vinPattern = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

type Server struct {
	Store  *store.Store
	LogDir string
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Route("/v1", func(r chi.Router) {
		r.Get("/stations", s.listStations)
		r.Get("/sessions", s.listSessions)
		r.Post("/sessions", s.startSession)
		r.Get("/sessions/{id}", s.getSession)
		r.Post("/sessions/{id}/stop", s.stopSession)
		r.Get("/vehicles/{vin}/logs", s.listLogs)
		r.Get("/vehicles/{vin}/logs/*", s.getLog)
	})
	return r
}

func (s *Server) listStations(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"stations": s.Store.Stations()})
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	vin := r.URL.Query().Get("vin")
	if vin != "" && !vinPattern.MatchString(vin) {
		writeError(w, http.StatusBadRequest, "invalid vin")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": s.Store.Sessions(vin)})
}

type startRequest struct {
	VIN       string `json:"vin"`
	StationID string `json:"station_id"`
	Connector int    `json:"connector"`
	SOCPct    int    `json:"soc_pct"`
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if !vinPattern.MatchString(req.VIN) {
		writeError(w, http.StatusBadRequest, "invalid vin")
		return
	}
	if req.SOCPct < 0 || req.SOCPct > 100 {
		writeError(w, http.StatusBadRequest, "soc_pct must be between 0 and 100")
		return
	}
	cs, err := s.Store.Start(req.VIN, req.StationID, req.Connector, req.SOCPct)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "station not found")
	case errors.Is(err, store.ErrAlreadyActive), errors.Is(err, store.ErrStationBusy):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusCreated, cs)
	}
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	cs, err := s.Store.Session(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

type stopRequest struct {
	EnergyKWh float64 `json:"energy_kwh"`
	EndSOCPct int     `json:"end_soc_pct"`
}

func (s *Server) stopSession(w http.ResponseWriter, r *http.Request) {
	var req stopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	cs, err := s.Store.Stop(chi.URLParam(r, "id"), req.EnergyKWh, req.EndSOCPct)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "session not found")
	case errors.Is(err, store.ErrNotActive):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, cs)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
