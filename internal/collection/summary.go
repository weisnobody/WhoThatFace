// Package collection contains collection-level catalog queries.
package collection

import (
	"context"
	"database/sql"
)

// Summary describes the current contents and processing state of a collection.
// Assignment counts are counts of identified faces, not distinct people.
type Summary struct {
	CreatedAt   string
	LastScanAt  string
	Photos      int `json:"photos"`
	Faces       int `json:"faces"`
	People      int `json:"people"`
	User        int `json:"user"`
	System      int `json:"system"`
	Provisional int `json:"provisional"`
	Other       int `json:"other"`
}

// LoadSummary returns the collection summary for collectionID.
func LoadSummary(ctx context.Context, db *sql.DB, collectionID string) (Summary, error) {
	var summary Summary
	err := db.QueryRowContext(ctx, `
		SELECT c.created_at,
		       COALESCE((SELECT MAX(COALESCE(completed_at, started_at, created_at)) FROM scan_runs WHERE collection_id = c.id), ''),
		       (SELECT COUNT(*) FROM photo_paths WHERE collection_id = c.id AND missing_at IS NULL),
		       COUNT(sf.face_id),
		       COUNT(DISTINCT CASE WHEN sf.person_id IS NOT NULL THEN sf.person_id END),
		       COALESCE(SUM(CASE WHEN sf.state = 'assigned-user' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN sf.state = 'assigned-system' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN sf.state = 'provisional' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN sf.state NOT IN ('assigned-user', 'assigned-system', 'provisional') THEN 1 ELSE 0 END), 0)
		FROM collections c
		LEFT JOIN (
			SELECT DISTINCT f.id AS face_id, COALESCE(ca.state, 'unassigned') AS state, ca.person_id
			FROM photo_paths pp
			JOIN analyses a ON a.asset_id = pp.asset_id
			JOIN faces f ON f.analysis_id = a.id
			LEFT JOIN current_face_assignments ca ON ca.face_id = f.id
			LEFT JOIN current_face_dispositions cd ON cd.face_id = f.id
			WHERE pp.collection_id = ? AND pp.missing_at IS NULL
			  AND a.status IN ('completed', 'completed_with_errors')
			  AND COALESCE(cd.disposition, '') <> 'false-detection'
		) sf ON 1 = 1
		WHERE c.id = ?
		GROUP BY c.id, c.created_at`, collectionID, collectionID).
		Scan(&summary.CreatedAt, &summary.LastScanAt, &summary.Photos, &summary.Faces, &summary.People, &summary.User, &summary.System, &summary.Provisional, &summary.Other)
	return summary, err
}
