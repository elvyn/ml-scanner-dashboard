package api

import (
	"net/http"
	"strconv"
	"strings"

	"ml-agent-dashboard/db"
)

func handleScans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if limit <= 0 || limit > 200 {
			limit = 50
		}

		scans, err := db.GetScans(limit, offset)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "database error")
			return
		}
		if scans == nil {
			scans = []db.ScanRow{}
		}
		respond(w, http.StatusOK, scans)

	case http.MethodDelete:
		idStr := strings.TrimPrefix(r.URL.Path, "/api/scans/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid scan id")
			return
		}
		if err := db.DeleteScan(id); err != nil {
			respondError(w, http.StatusInternalServerError, "database error")
			return
		}
		respond(w, http.StatusOK, map[string]bool{"ok": true})

	default:
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
