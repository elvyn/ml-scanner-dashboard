package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"ml-agent-dashboard/db"
	"ml-agent-dashboard/models"
)

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer r.Body.Close()

	var report models.Report
	if err := json.Unmarshal(body, &report); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	var agentsJSON []byte
	if len(body) > 0 {
		var raw map[string]interface{}
		if json.Unmarshal(body, &raw) == nil {
			if agents, ok := raw["agents"]; ok {
				agentsJSON, _ = json.Marshal(agents)
			}
		}
	}

	scanID, err := db.InsertScan(&report, string(agentsJSON), string(body))
	if err != nil {
		log.Printf("Error inserting scan: %v", err)
		respondError(w, http.StatusInternalServerError, "database error")
		return
	}

	log.Printf("Ingested scan #%d from %s (%d agents, %d secrets)",
		scanID, report.Hostname, report.Summary.TotalAgents, report.Summary.TotalSecrets)

	respond(w, http.StatusOK, map[string]interface{}{
		"ok":      true,
		"scan_id": scanID,
	})
}

func marshalJSON(data interface{}) ([]byte, error) {
	return json.Marshal(data)
}
