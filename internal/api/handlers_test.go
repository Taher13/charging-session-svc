package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Taher13/charging-session-svc/internal/store"
)

func newTestServer() *Server {
	fixed := func() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) }
	return &Server{Store: store.New(fixed), LogDir: "../../var/logs"}
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthz(t *testing.T) {
	rec := do(t, newTestServer().Routes(), http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestListStations(t *testing.T) {
	rec := do(t, newTestServer().Routes(), http.MethodGet, "/v1/stations", "")
	var body struct{ Stations []store.Station }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Stations) != 3 || body.Stations[0].ID != "st-001" {
		t.Fatalf("unexpected stations: %+v", body.Stations)
	}
}

func TestStartAndStopSession(t *testing.T) {
	h := newTestServer().Routes()
	rec := do(t, h, http.MethodPost, "/v1/sessions", `{"vin":"ZZZEV1A29RA000102","station_id":"st-002","connector":1,"soc_pct":22}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("start status = %d body=%s", rec.Code, rec.Body)
	}
	var cs store.Session
	_ = json.Unmarshal(rec.Body.Bytes(), &cs)
	if cs.Status != "active" || cs.ID != "cs-0002" {
		t.Fatalf("unexpected session %+v", cs)
	}

	rec = do(t, h, http.MethodPost, "/v1/sessions", `{"vin":"ZZZEV1A29RA000102","station_id":"st-001","connector":2,"soc_pct":22}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second start status = %d", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/v1/sessions/cs-0002/stop", `{"energy_kwh":31.5,"end_soc_pct":70}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("stop status = %d", rec.Code)
	}
	rec = do(t, h, http.MethodPost, "/v1/sessions/cs-0002/stop", `{"energy_kwh":1,"end_soc_pct":71}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second stop status = %d", rec.Code)
	}
}

func TestStartSessionValidation(t *testing.T) {
	h := newTestServer().Routes()
	cases := map[string]string{
		"bad vin":       `{"vin":"NOTAVIN","station_id":"st-001","connector":1}`,
		"bad connector": `{"vin":"ZZZEV1A20RA000103","station_id":"st-002","connector":9}`,
		"bad soc":       `{"vin":"ZZZEV1A20RA000103","station_id":"st-002","connector":1,"soc_pct":140}`,
	}
	for name, body := range cases {
		if rec := do(t, h, http.MethodPost, "/v1/sessions", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", name, rec.Code)
		}
	}
	if rec := do(t, h, http.MethodPost, "/v1/sessions", `{"vin":"ZZZEV1A20RA000103","station_id":"st-404","connector":1}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown station: status = %d", rec.Code)
	}
}

func TestListSessionsByVIN(t *testing.T) {
	rec := do(t, newTestServer().Routes(), http.MethodGet, "/v1/sessions?vin=ZZZEV1A27RA000101", "")
	var body struct{ Sessions []store.Session }
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Sessions) != 1 || body.Sessions[0].ID != "cs-0001" {
		t.Fatalf("unexpected sessions %+v", body.Sessions)
	}
}

func TestListLogs(t *testing.T) {
	rec := do(t, newTestServer().Routes(), http.MethodGet, "/v1/vehicles/ZZZEV1A27RA000101/logs", "")
	var body struct{ Logs []string }
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Logs) != 3 || body.Logs[0] != "bms.log" {
		t.Fatalf("unexpected logs %+v", body.Logs)
	}
}

func TestGetLog(t *testing.T) {
	rec := do(t, newTestServer().Routes(), http.MethodGet, "/v1/vehicles/ZZZEV1A27RA000101/logs/bms.log", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ZZZEV1A27RA000101") {
		t.Fatalf("status = %d body=%q", rec.Code, rec.Body)
	}
}
