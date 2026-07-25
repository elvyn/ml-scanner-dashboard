package api

import (
	"net/http"
	"strings"

	"ml-agent-dashboard/db"
)

func NewRouter(staticDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/webhook", handleWebhook)
	mux.HandleFunc("/api/scans", handleScans)
	mux.HandleFunc("/api/scans/", handleScanByID)
	mux.HandleFunc("/api/secrets", handleSecrets)
	mux.HandleFunc("/api/history", handleHistory)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/filters/", handleFilters)
	mux.HandleFunc("/health", handleHealth)

	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/health" {
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})

	return Logging(CORS(mux))
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	var json []byte
	var err error

	switch v := data.(type) {
	case []byte:
		json = v
	default:
		json, err = marshalJSON(data)
		if err != nil {
			http.Error(w, `{"error":"marshal error"}`, http.StatusInternalServerError)
			return
		}
	}

	w.Write(json)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"error":"` + msg + `"}`))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	count := db.CountSecrets("")
	respond(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"secrets": count,
	})
}
