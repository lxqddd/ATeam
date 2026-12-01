package store

import (
	"database/sql"
)

func (r *ProviderRepo) ReferencingAgents(providerID string) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT a.name FROM agents a
		 JOIN models m ON a.model_id=m.id
		 WHERE m.provider_id=? ORDER BY a.name`,
		providerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNames(rows)
}

func (r *ProviderRepo) ReferencingAgentsForModel(modelID string) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT name FROM agents WHERE model_id=? ORDER BY name`, modelID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNames(rows)
}

func (r *ProviderRepo) LeadModelUsesProvider(providerID string) (bool, error) {
	var leadModelID string
	err := r.db.QueryRow(
		`SELECT value FROM app_settings WHERE key='leadModelId'`,
	).Scan(&leadModelID)
	if err == sql.ErrNoRows || leadModelID == "" {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var count int
	if err := r.db.QueryRow(
		`SELECT COUNT(*) FROM models WHERE id=? AND provider_id=?`,
		leadModelID, providerID,
	).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func scanNames(rows *sql.Rows) ([]string, error) {
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
