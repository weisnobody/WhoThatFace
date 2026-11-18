package collection

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/weisnobody/whothatface/internal/db"
)

func TestLoadSummary(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "summary.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	_, err = database.ExecContext(ctx, `
		INSERT INTO collections (id, name, root_path, created_at, updated_at) VALUES ('collection-1', 'Photos', '/photos', '2026-01-02T03:04:05Z', '2026-01-02T03:04:05Z');
		INSERT INTO scan_runs (id, collection_id, status, started_at, completed_at, created_at) VALUES ('scan-1', 'collection-1', 'completed', '2026-02-03T04:05:06Z', '2026-02-03T04:06:06Z', '2026-02-03T04:05:06Z');
		INSERT INTO photo_assets (id, content_sha256, byte_size, media_kind, created_at, updated_at) VALUES ('asset-1', 'hash-1', 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP), ('asset-2', 'hash-2', 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO photo_paths (id, collection_id, asset_id, relative_path, first_seen_at, last_seen_at, file_size, media_kind) VALUES ('path-1', 'collection-1', 'asset-1', 'one.jpg', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 'still'), ('path-2', 'collection-1', 'asset-2', 'two.jpg', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 'still');
		INSERT INTO pipelines (id, model_family, model_version, model_checksums_json, detector_config_json, preprocessing_config_json, embedding_dimension, embedding_dtype, normalization, execution_provider, dependency_versions_json, created_at) VALUES ('pipeline-1', 'test', '1', '{}', '{}', '{}', 2, 'float32', 'l2', 'cpu', '{}', CURRENT_TIMESTAMP);
		INSERT INTO analyses (id, asset_id, pipeline_id, status, created_at) VALUES ('analysis-1', 'asset-1', 'pipeline-1', 'completed', CURRENT_TIMESTAMP), ('analysis-2', 'asset-2', 'pipeline-1', 'completed', CURRENT_TIMESTAMP);
		INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, created_at) VALUES ('face-1', 'analysis-1', 0, 0, 0, 1, 1, CURRENT_TIMESTAMP), ('face-2', 'analysis-1', 1, 0, 0, 1, 1, CURRENT_TIMESTAMP), ('face-3', 'analysis-2', 0, 0, 0, 1, 1, CURRENT_TIMESTAMP);
		INSERT INTO people (id, name, created_at, updated_at) VALUES ('person-1', 'Alice', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP), ('person-2', 'Bob', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO assignment_events (id, face_id, person_id, new_state, actor_type, action, created_at) VALUES ('event-1', 'face-1', 'person-1', 'assigned-user', 'user', 'test', CURRENT_TIMESTAMP), ('event-2', 'face-2', 'person-2', 'assigned-system', 'system', 'test', CURRENT_TIMESTAMP), ('event-3', 'face-3', NULL, 'unknown', 'system', 'test', CURRENT_TIMESTAMP);
		INSERT INTO current_face_assignments (face_id, person_id, state, event_id, updated_at) VALUES ('face-1', 'person-1', 'assigned-user', 'event-1', CURRENT_TIMESTAMP), ('face-2', 'person-2', 'assigned-system', 'event-2', CURRENT_TIMESTAMP), ('face-3', NULL, 'unknown', 'event-3', CURRENT_TIMESTAMP)`)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := LoadSummary(ctx, database, "collection-1")
	if err != nil {
		t.Fatal(err)
	}
	if summary.CreatedAt != "2026-01-02T03:04:05Z" || summary.LastScanAt != "2026-02-03T04:06:06Z" {
		t.Fatalf("timestamps = %+v", summary)
	}
	if summary.Photos != 2 || summary.Faces != 3 || summary.People != 2 || summary.User != 1 || summary.System != 1 || summary.Provisional != 0 || summary.Other != 1 {
		t.Fatalf("summary = %+v", summary)
	}
}
