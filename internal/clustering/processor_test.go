package clustering

import (
	"context"
	"database/sql"
	"encoding/binary"
	"math"
	"path/filepath"
	"sync"
	"testing"

	"github.com/weisnobody/whothatface/internal/db"
	"github.com/weisnobody/whothatface/internal/review"
)

func TestProcessorRunsAndActivatesClustering(t *testing.T) {
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "processor.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, faceID := range []string{"face-a", "face-b"} {
		_, err = database.Exec(`INSERT INTO photo_assets (id, content_sha256, byte_size, media_kind, created_at, updated_at) VALUES (?, ?, 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, "asset-"+faceID, "hash-"+faceID)
		if err != nil {
			t.Fatal(err)
		}
		_, err = database.Exec(`INSERT INTO pipelines (id, model_family, model_version, model_checksums_json, detector_config_json, preprocessing_config_json, embedding_dimension, embedding_dtype, normalization, execution_provider, dependency_versions_json, created_at) VALUES (?, 'test', '1', '{}', '{}', '{}', 2, 'float32', 'l2', 'cpu', '{}', CURRENT_TIMESTAMP)`, "pipeline-"+faceID)
		if err != nil {
			t.Fatal(err)
		}
		_, err = database.Exec(`INSERT INTO analyses (id, asset_id, pipeline_id, status, created_at) VALUES (?, ?, ?, 'completed', CURRENT_TIMESTAMP)`, "analysis-"+faceID, "asset-"+faceID, "pipeline-"+faceID)
		if err != nil {
			t.Fatal(err)
		}
		blob := make([]byte, 8)
		if faceID == "face-a" {
			binary.LittleEndian.PutUint32(blob[0:], math.Float32bits(1))
			binary.LittleEndian.PutUint32(blob[4:], math.Float32bits(0))
		} else {
			binary.LittleEndian.PutUint32(blob[0:], math.Float32bits(.99))
			binary.LittleEndian.PutUint32(blob[4:], math.Float32bits(.1))
		}
		_, err = database.Exec(`INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, created_at) VALUES (?, ?, 0, 0, 0, 1, 1, ?, 2, 'float32', 1, CURRENT_TIMESTAMP)`, faceID, "analysis-"+faceID, blob)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.Exec(`INSERT INTO people (id, name, is_provisional, created_at, updated_at) VALUES ('recognized-person', 'Recognized', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP); INSERT INTO recognition_candidates (id, face_id, person_id, rank, similarity, margin, support_count, quality, detection_confidence, evidence, created_at) VALUES ('candidate-face-a', 'face-a', 'recognized-person', 1, 0.10, 0.01, 1, 0.5, 0.5, 'manual-review', CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	runID, err := NewProcessor(database, Config{K: 1, SimilarityThreshold: .9}).Run(context.Background(), "all")
	if err != nil {
		t.Fatal(err)
	}
	var status string
	if err := database.QueryRow(`SELECT status FROM clustering_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "active" {
		t.Errorf("status = %q", status)
	}
	var assignmentState, assignedPerson, reviewStatus string
	if err := database.QueryRow(`SELECT COALESCE(ca.state, ''), COALESCE(ca.person_id, ''), c.review_status FROM current_face_assignments ca JOIN cluster_memberships cm ON cm.face_id = ca.face_id JOIN clusters c ON c.id = cm.cluster_id WHERE ca.face_id = 'face-a' AND c.clustering_run_id = ?`, runID).Scan(&assignmentState, &assignedPerson, &reviewStatus); err != nil {
		t.Fatal(err)
	}
	if assignmentState != "provisional" || assignedPerson == "recognized-person" || reviewStatus != "needs-review" {
		t.Fatalf("disagreement assignment = %q/%q, cluster review status = %q; want provisional cluster person and needs-review", assignmentState, assignedPerson, reviewStatus)
	}
}

func TestProcessorDryRunDoesNotApplyStateAndCanBeAcceptedOnce(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	processor := NewProcessor(database, Config{K: 1, SimilarityThreshold: .9})
	runID, err := processor.RunWithOptions(context.Background(), "all", RunOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	var status string
	if err := database.QueryRow(`SELECT status FROM clustering_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("dry-run status = %q", status)
	}
	for _, query := range []string{
		`SELECT COUNT(*) FROM current_face_assignments`,
		`SELECT COUNT(*) FROM assignment_events`,
		`SELECT COUNT(*) FROM people WHERE is_provisional = 1`,
		`SELECT COUNT(*) FROM reference_recommendations`,
		`SELECT COUNT(*) FROM person_representatives`,
	} {
		var count int
		if err := database.QueryRow(query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("dry-run query %q count = %d", query, count)
		}
	}
	if err := processor.Accept(context.Background(), runID); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow(`SELECT status FROM clustering_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "active" {
		t.Fatalf("accepted status = %q", status)
	}
	if err := processor.Accept(context.Background(), runID); err == nil {
		t.Fatal("second acceptance succeeded")
	}
}

func TestAcceptLeavesMixedClustersForReview(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	for _, personID := range []string{"alice", "bob"} {
		if _, err := database.Exec(`INSERT INTO people (id, name, is_provisional, created_at, updated_at) VALUES (?, ?, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, personID, personID); err != nil {
			t.Fatal(err)
		}
	}
	reviewStore := review.NewStore(database)
	for faceID, personID := range map[string]string{"face-a": "alice", "face-b": "bob"} {
		if err := reviewStore.InitializeFace(context.Background(), faceID, review.Actor{Type: "system"}); err != nil {
			t.Fatal(err)
		}
		if _, err := reviewStore.Assign(context.Background(), faceID, personID, review.AssignedUser, review.Actor{Type: "user"}, review.Evidence{}, "test"); err != nil {
			t.Fatal(err)
		}
	}
	processor := NewProcessor(database, Config{K: 1, SimilarityThreshold: .9, AlgorithmVersion: AlgorithmMutualKNNV1})
	runID, err := processor.RunWithOptions(context.Background(), "all", RunOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := processor.Accept(context.Background(), runID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM assignment_events WHERE clustering_run_id = ?`, runID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mixed acceptance wrote %d assignment events", count)
	}
}

func TestAcceptRollsBackWhenAProtectedFaceBlocksPromotion(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	if _, err := database.Exec(`INSERT INTO people (id, name, is_provisional, created_at, updated_at) VALUES ('alice', 'Alice', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	store := review.NewStore(database)
	if err := store.InitializeFace(context.Background(), "face-a", review.Actor{Type: "system"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Assign(context.Background(), "face-a", "alice", review.AssignedUser, review.Actor{Type: "user"}, review.Evidence{}, "test"); err != nil {
		t.Fatal(err)
	}
	runStore := NewRunStore(database)
	runID, err := runStore.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := runStore.PersistResult(context.Background(), runID, Result{Clusters: []Cluster{{Key: "cluster", FaceIDs: []string{"face-a", "face-b"}, ProposedPersonID: "alice", Purity: 1, Connectivity: 1}}}); err != nil {
		t.Fatal(err)
	}
	if err := NewProcessor(database, DefaultConfig()).Accept(context.Background(), runID); err == nil {
		t.Fatal("protected-face acceptance succeeded")
	}
	var status string
	if err := database.QueryRow(`SELECT status FROM clustering_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("rollback status = %q", status)
	}
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM assignment_events WHERE clustering_run_id = ?`, runID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rollback left %d assignment events", count)
	}
}

func TestAcceptConcurrentCallsPromoteOnlyOnce(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	processor := NewProcessor(database, Config{K: 1, SimilarityThreshold: .9})
	runID, err := processor.RunWithOptions(context.Background(), "all", RunOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() { defer wait.Done(); results <- processor.Accept(context.Background(), runID) }()
	}
	wait.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent acceptance successes = %d", successes)
	}
}

func newProcessorTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "processor-candidate.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	for _, faceID := range []string{"face-a", "face-b"} {
		if _, err := database.Exec(`INSERT INTO photo_assets (id, content_sha256, byte_size, media_kind, created_at, updated_at) VALUES (?, ?, 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, "asset-"+faceID, "hash-"+faceID); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(`INSERT INTO pipelines (id, model_family, model_version, model_checksums_json, detector_config_json, preprocessing_config_json, embedding_dimension, embedding_dtype, normalization, execution_provider, dependency_versions_json, created_at) VALUES (?, 'test', '1', '{}', '{}', '{}', 2, 'float32', 'l2', 'cpu', '{}', CURRENT_TIMESTAMP)`, "pipeline-"+faceID); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(`INSERT INTO analyses (id, asset_id, pipeline_id, status, created_at) VALUES (?, ?, ?, 'completed', CURRENT_TIMESTAMP)`, "analysis-"+faceID, "asset-"+faceID, "pipeline-"+faceID); err != nil {
			t.Fatal(err)
		}
		blob := make([]byte, 8)
		if faceID == "face-a" {
			binary.LittleEndian.PutUint32(blob[0:], math.Float32bits(1))
		} else {
			binary.LittleEndian.PutUint32(blob[0:], math.Float32bits(.99))
			binary.LittleEndian.PutUint32(blob[4:], math.Float32bits(.1))
		}
		if _, err := database.Exec(`INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, created_at) VALUES (?, ?, 0, 0, 0, 1, 1, ?, 2, 'float32', 1, CURRENT_TIMESTAMP)`, faceID, "analysis-"+faceID, blob); err != nil {
			t.Fatal(err)
		}
	}
	return database
}
