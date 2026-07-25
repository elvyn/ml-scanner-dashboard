package db

import (
	"encoding/json"
	"fmt"
	"strings"

	"ml-agent-dashboard/models"
)

func InsertScan(report *models.Report, agentsJSON, rawJSON string) (int64, error) {
	s := report.Summary
	result, err := DB.Exec(`
		INSERT INTO scans (scan_time, hostname, platform,
			total_agents, total_configs, total_mcp_servers, total_secrets,
			critical_secrets, high_secrets, medium_secrets, exposed_secrets,
			world_readable_files, agents_json, raw_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		report.ScanTime.Format("2006-01-02T15:04:05Z"),
		report.Hostname,
		report.Platform,
		s.TotalAgents, s.TotalConfigs, s.TotalMCPServers, s.TotalSecrets,
		s.CriticalSecrets, s.HighSecrets, s.MediumSecrets, s.ExposedSecrets,
		s.WorldReadableFiles,
		agentsJSON, rawJSON,
	)
	if err != nil {
		return 0, err
	}

	scanID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, agent := range report.Agents {
		for _, secret := range agent.Secrets {
			_, err := DB.Exec(`
				INSERT INTO secrets (scan_id, type, service, severity, location, masked_value, context, agent_name, line)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				scanID, string(secret.Type), secret.Service, string(secret.Severity),
				secret.Location, secret.MaskedValue, secret.Context, agent.Name, secret.Line,
			)
			if err != nil {
				return 0, err
			}
		}
	}

	return scanID, nil
}

func GetScans(limit, offset int) ([]models.ScanRow, error) {
	rows, err := DB.Query(`
		SELECT id, scan_time, hostname, platform,
			total_agents, total_configs, total_mcp_servers, total_secrets,
			critical_secrets, high_secrets, medium_secrets, exposed_secrets,
			world_readable_files, created_at
		FROM scans ORDER BY scan_time DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scans []models.ScanRow
	for rows.Next() {
		var s models.ScanRow
		err := rows.Scan(&s.ID, &s.ScanTime, &s.Hostname, &s.Platform,
			&s.TotalAgents, &s.TotalConfigs, &s.TotalMCPServers, &s.TotalSecrets,
			&s.CriticalSecrets, &s.HighSecrets, &s.MediumSecrets, &s.ExposedSecrets,
			&s.WorldReadableFiles, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		scans = append(scans, s)
	}
	return scans, nil
}

func GetScanByID(id int64) (*models.Report, error) {
	row := DB.QueryRow(`
		SELECT scan_time, hostname, platform, agents_json, raw_json
		FROM scans WHERE id = ?`, id)

	var scanTime, hostname, platform, agentsJSON, rawJSON string
	err := row.Scan(&scanTime, &hostname, &platform, &agentsJSON, &rawJSON)
	if err != nil {
		return nil, err
	}

	var report models.Report
	if err := json.Unmarshal([]byte(rawJSON), &report); err != nil {
		return nil, err
	}
	return &report, nil
}

func GetLatestScan() (*models.Report, error) {
	row := DB.QueryRow(`
		SELECT raw_json FROM scans ORDER BY scan_time DESC LIMIT 1`)

	var rawJSON string
	err := row.Scan(&rawJSON)
	if err != nil {
		return nil, err
	}

	var report models.Report
	if err := json.Unmarshal([]byte(rawJSON), &report); err != nil {
		return nil, err
	}
	return &report, nil
}

func DeleteScan(id int64) error {
	_, err := DB.Exec("DELETE FROM scans WHERE id = ?", id)
	return err
}

func GetSecrets(severity, service, agentName string, scanID *int64, limit, offset int) ([]models.SecretRow, error) {
	query := "SELECT id, scan_id, type, service, severity, location, masked_value, context, agent_name, line, created_at FROM secrets WHERE 1=1"
	var args []interface{}

	if severity != "" {
		query += " AND severity = ?"
		args = append(args, severity)
	}
	if service != "" {
		query += " AND service = ?"
		args = append(args, service)
	}
	if agentName != "" {
		query += " AND agent_name = ?"
		args = append(args, agentName)
	}
	if scanID != nil {
		query += " AND scan_id = ?"
		args = append(args, *scanID)
	}

	query += " ORDER BY CASE severity WHEN 'exposed' THEN 1 WHEN 'critical' THEN 2 WHEN 'high' THEN 3 WHEN 'medium' THEN 4 WHEN 'low' THEN 5 ELSE 6 END, created_at DESC"
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var secrets []models.SecretRow
	for rows.Next() {
		var s models.SecretRow
		err := rows.Scan(&s.ID, &s.ScanID, &s.Type, &s.Service, &s.Severity,
			&s.Location, &s.MaskedValue, &s.Context, &s.AgentName, &s.Line, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, s)
	}
	return secrets, nil
}

func GetStats() (*models.Stats, error) {
	var stats models.Stats

	DB.QueryRow("SELECT COUNT(*) FROM scans").Scan(&stats.TotalScans)
	DB.QueryRow("SELECT COALESCE(SUM(total_secrets), 0) FROM scans").Scan(&stats.TotalSecrets)
	DB.QueryRow("SELECT COALESCE(SUM(critical_secrets), 0) FROM scans").Scan(&stats.CriticalSecrets)
	DB.QueryRow("SELECT COALESCE(SUM(high_secrets), 0) FROM scans").Scan(&stats.HighSecrets)
	DB.QueryRow("SELECT COALESCE(SUM(medium_secrets), 0) FROM scans").Scan(&stats.MediumSecrets)
	DB.QueryRow("SELECT COALESCE(SUM(exposed_secrets), 0) FROM scans").Scan(&stats.ExposedSecrets)
	DB.QueryRow("SELECT COALESCE(SUM(world_readable_files), 0) FROM scans").Scan(&stats.WorldReadableFiles)
	DB.QueryRow("SELECT COALESCE(MAX(total_agents), 0) FROM scans").Scan(&stats.TotalAgents)
	DB.QueryRow("SELECT COALESCE(MAX(total_mcp_servers), 0) FROM scans").Scan(&stats.TotalMCPServers)

	return &stats, nil
}

func GetHistory(days int) ([]models.HistoryPoint, error) {
	rows, err := DB.Query(`
		SELECT scan_time, hostname, total_secrets, critical_secrets, exposed_secrets, high_secrets
		FROM scans
		WHERE scan_time >= datetime('now', ?)
		ORDER BY scan_time ASC`,
		fmt.Sprintf("-%d days", days),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []models.HistoryPoint
	for rows.Next() {
		var p models.HistoryPoint
		err := rows.Scan(&p.ScanTime, &p.Hostname, &p.TotalSecrets, &p.Critical, &p.Exposed, &p.High)
		if err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, nil
}

func GetDistinctValues(column string) ([]string, error) {
	valid := map[string]bool{"service": true, "severity": true, "agent_name": true}
	if !valid[column] {
		return nil, fmt.Errorf("invalid column: %s", column)
	}

	rows, err := DB.Query(fmt.Sprintf("SELECT DISTINCT %s FROM secrets WHERE %s != '' ORDER BY %s", column, column, column))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values []string
	for rows.Next() {
		var v string
		rows.Scan(&v)
		values = append(values, v)
	}
	return values, nil
}

func CountSecrets(filter string) int {
	var count int
	query := "SELECT COUNT(*) FROM secrets"
	if filter != "" {
		query += " WHERE " + filter
	}
	DB.QueryRow(query).Scan(&count)
	return count
}

func BuildFilter(severity, service, agentName string) string {
	var parts []string
	if severity != "" {
		parts = append(parts, "severity='"+strings.ReplaceAll(severity, "'", "''")+"'")
	}
	if service != "" {
		parts = append(parts, "service='"+strings.ReplaceAll(service, "'", "''")+"'")
	}
	if agentName != "" {
		parts = append(parts, "agent_name='"+strings.ReplaceAll(agentName, "'", "''")+"'")
	}
	return strings.Join(parts, " AND ")
}
