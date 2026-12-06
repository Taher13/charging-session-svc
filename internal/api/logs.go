package api

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"

	"github.com/go-chi/chi/v5"
)

func (s *Server) listLogs(w http.ResponseWriter, r *http.Request) {
	vin := chi.URLParam(r, "vin")
	if !vinPattern.MatchString(vin) {
		writeError(w, http.StatusBadRequest, "invalid vin")
		return
	}
	entries, err := os.ReadDir(filepath.Join(s.LogDir, vin))
	if errors.Is(err, fs.ErrNotExist) {
		writeJSON(w, http.StatusOK, map[string]any{"vin": vin, "logs": []string{}})
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	names := []string{}
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	writeJSON(w, http.StatusOK, map[string]any{"vin": vin, "logs": names})
}

func (s *Server) getLog(w http.ResponseWriter, r *http.Request) {
	vin := chi.URLParam(r, "vin")
	name := chi.URLParam(r, "*")
	if name == "" {
		writeError(w, http.StatusBadRequest, "missing log name")
		return
	}
	data, err := os.ReadFile(filepath.Join(s.LogDir, vin, name))
	if errors.Is(err, fs.ErrNotExist) {
		writeError(w, http.StatusNotFound, "log not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(name)+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
