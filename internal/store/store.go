package store

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyActive = errors.New("vehicle already has an active session")
	ErrNotActive     = errors.New("session is not active")
	ErrStationBusy   = errors.New("connector is busy")
)

type Station struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	City       string  `json:"city"`
	Connectors int     `json:"connectors"`
	MaxKW      float64 `json:"max_kw"`
}

type Session struct {
	ID          string     `json:"id"`
	VIN         string     `json:"vin"`
	StationID   string     `json:"station_id"`
	Connector   int        `json:"connector"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	EnergyKWh   float64    `json:"energy_kwh"`
	StartSOCPct int        `json:"start_soc_pct"`
	EndSOCPct   *int       `json:"end_soc_pct,omitempty"`
}

type Store struct {
	mu       sync.RWMutex
	stations map[string]Station
	sessions map[string]*Session
	seq      int
	now      func() time.Time
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	s := &Store{stations: map[string]Station{}, sessions: map[string]*Session{}, now: now}
	s.seed()
	return s
}

func (s *Store) seed() {
	for _, st := range []Station{
		{ID: "st-001", Name: "Harbor Lot A", City: "Bayview", Connectors: 4, MaxKW: 250},
		{ID: "st-002", Name: "Ridge Plaza", City: "Northgate", Connectors: 2, MaxKW: 150},
		{ID: "st-003", Name: "Depot 7", City: "Eastfield", Connectors: 6, MaxKW: 350},
	} {
		s.stations[st.ID] = st
	}
	base := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	end := base.Add(42 * time.Minute)
	endSOC := 81
	s.sessions["cs-0001"] = &Session{ID: "cs-0001", VIN: "ZZZEV1A27RA000101", StationID: "st-001", Connector: 1,
		Status: "completed", StartedAt: base, EndedAt: &end, EnergyKWh: 54.2, StartSOCPct: 18, EndSOCPct: &endSOC}
	s.seq = 1
}

func (s *Store) Stations() []Station {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Station, 0, len(s.stations))
	for _, st := range s.stations {
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Sessions(vin string) []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Session{}
	for _, cs := range s.sessions {
		if vin == "" || cs.VIN == vin {
			out = append(out, *cs)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Session(id string) (Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cs, ok := s.sessions[id]
	if !ok {
		return Session{}, ErrNotFound
	}
	return *cs, nil
}

func (s *Store) Start(vin, stationID string, connector, socPct int) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.stations[stationID]
	if !ok {
		return Session{}, ErrNotFound
	}
	if connector < 1 || connector > st.Connectors {
		return Session{}, fmt.Errorf("connector must be between 1 and %d", st.Connectors)
	}
	for _, cs := range s.sessions {
		if cs.Status != "active" {
			continue
		}
		if cs.VIN == vin {
			return Session{}, ErrAlreadyActive
		}
		if cs.StationID == stationID && cs.Connector == connector {
			return Session{}, ErrStationBusy
		}
	}
	s.seq++
	cs := &Session{ID: fmt.Sprintf("cs-%04d", s.seq), VIN: vin, StationID: stationID, Connector: connector,
		Status: "active", StartedAt: s.now().UTC(), StartSOCPct: socPct}
	s.sessions[cs.ID] = cs
	return *cs, nil
}

func (s *Store) Stop(id string, energyKWh float64, endSOC int) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cs, ok := s.sessions[id]
	if !ok {
		return Session{}, ErrNotFound
	}
	if cs.Status != "active" {
		return Session{}, ErrNotActive
	}
	t := s.now().UTC()
	cs.Status = "completed"
	cs.EndedAt = &t
	cs.EnergyKWh = energyKWh
	cs.EndSOCPct = &endSOC
	return *cs, nil
}
