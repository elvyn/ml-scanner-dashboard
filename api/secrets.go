package api

import (
	"net/http"
	"strconv"
	"strings"

	"ml-agent-dashboard/db"
)

func handleScanByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/scans/")
	if idStr == "" || idStr == "latest" {
		report, err := db.GetLatestScan()
		if err != nil {
			respondError(w, http.StatusNotFound, "no scans found")
			return
		}
		respond(w, http.StatusOK, report)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid scan id")
		return
	}

	report, err := db.GetScanByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "scan not found")
		return
	}
	respond(w, http.StatusOK, report)
}

func handleSecrets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	q := r.URL.Query()
	severity := q.Get("severity")
	service := q.Get("service")
	agentName := q.Get("agent")
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	if limit <= 0 || limit > 500 {
		limit = 100
	}

	var scanID *int64
	if s := q.Get("scan_id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			scanID = &id
		}
	}

	secrets, err := db.GetSecrets(severity, service, agentName, scanID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if secrets == nil {
		secrets = []db.SecretRow{}
	}
	respond(w, http.StatusOK, secrets)
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 30
	}

	history, err := db.GetHistory(days)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	if history == nil {
		history = []db.HistoryPoint{}
	}
	respond(w, http.StatusOK, history)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	stats, err := db.GetStats()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}
	respond(w, http.StatusOK, stats)
}

func handleFilters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	column := strings.TrimPrefix(r.URL.Path, "/api/filters/")
	values, err := db.GetDistinctValues(column)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if values == nil {
		values = []string{}
	}
	respond(w, http.StatusOK, values)
}
