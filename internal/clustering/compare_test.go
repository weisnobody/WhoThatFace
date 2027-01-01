package clustering

import (
	"context"
	"reflect"
	"testing"
)

func TestCompareRunsReportsSplitMovementAndProposedPersonChange(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	for _, person := range []string{"person-base", "person-candidate"} {
		if _, err := database.Exec(`INSERT INTO people (id, name, is_provisional, created_at, updated_at) VALUES (?, ?, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, person, person); err != nil {
			t.Fatal(err)
		}
	}
	store := NewRunStore(database)
	baseID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), baseID, Result{Clusters: []Cluster{{Key: "base", FaceIDs: []string{"face-a", "face-b"}, ProposedPersonID: "person-base", Purity: 1, Consistency: .8, Connectivity: 1}}}); err != nil {
		t.Fatal(err)
	}
	candidateID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), candidateID, Result{Clusters: []Cluster{{Key: "candidate-a", FaceIDs: []string{"face-a"}, ProposedPersonID: "person-candidate", Purity: 1, Connectivity: 1}, {Key: "candidate-b", FaceIDs: []string{"face-b"}, Purity: 1, Connectivity: 1}}}); err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareRuns(context.Background(), database, baseID, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	if comparison.CommonFaces != 2 || comparison.Splits != 1 || comparison.MovedFaces != 2 || comparison.UnchangedFaces != 0 {
		t.Fatalf("comparison = %+v", comparison)
	}
	if len(comparison.ProposedPersonChanges) != 2 {
		t.Fatalf("proposed changes = %+v", comparison.ProposedPersonChanges)
	}
	if comparison.BaseAverageConsistency < .79 || comparison.BaseAverageConsistency > .81 {
		t.Fatalf("base consistency = %v", comparison.BaseAverageConsistency)
	}
}

func TestCompareRunsReportsInputDifferencesAndMissingRun(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	baseID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), baseID, Result{Clusters: []Cluster{{Key: "a", FaceIDs: []string{"face-a"}}}}); err != nil {
		t.Fatal(err)
	}
	candidateID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), candidateID, Result{Clusters: []Cluster{{Key: "a", FaceIDs: []string{"face-a"}}, {Key: "b", FaceIDs: []string{"face-b"}}}}); err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareRuns(context.Background(), database, baseID, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	if comparison.FacesOnlyInCandidate != 1 || comparison.NewlyClusteredFaces != 1 || len(comparison.Warnings) == 0 {
		t.Fatalf("comparison = %+v", comparison)
	}
	if _, err := CompareRuns(context.Background(), database, baseID, "missing"); err == nil {
		t.Fatal("missing run comparison succeeded")
	}
}

func TestCompareRunsReportsIdenticalMergeSingletonAndFailedStatus(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	makeRun := func(clusters []Cluster) string {
		runID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.PersistResult(context.Background(), runID, Result{Clusters: clusters}); err != nil {
			t.Fatal(err)
		}
		return runID
	}
	identicalBase := makeRun([]Cluster{{Key: "same", FaceIDs: []string{"face-a", "face-b"}}})
	identicalCandidate := makeRun([]Cluster{{Key: "same", FaceIDs: []string{"face-a", "face-b"}}})
	identical, err := CompareRuns(context.Background(), database, identicalBase, identicalCandidate)
	if err != nil {
		t.Fatal(err)
	}
	if identical.UnchangedFaces != 2 || identical.MovedFaces != 0 {
		t.Fatalf("identical comparison = %+v", identical)
	}
	mergeBase := makeRun([]Cluster{{Key: "a", FaceIDs: []string{"face-a"}}, {Key: "b", FaceIDs: []string{"face-b"}}})
	mergeCandidate := makeRun([]Cluster{{Key: "merged", FaceIDs: []string{"face-a", "face-b"}}})
	merged, err := CompareRuns(context.Background(), database, mergeBase, mergeCandidate)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Merges != 1 || merged.BaseSingletons != 2 || merged.CandidateMultiFaceClusters != 1 {
		t.Fatalf("merge comparison = %+v", merged)
	}
	if _, err := database.Exec(`UPDATE clustering_runs SET status = 'failed' WHERE id = ?`, mergeCandidate); err != nil {
		t.Fatal(err)
	}
	failed, err := CompareRuns(context.Background(), database, mergeBase, mergeCandidate)
	if err != nil {
		t.Fatal(err)
	}
	if len(failed.Warnings) == 0 {
		t.Fatal("failed comparison has no warnings")
	}
}

func TestCompareRunsWarnsForIncompleteStatuses(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	baseID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), baseID, Result{Clusters: []Cluster{{Key: "a", FaceIDs: []string{"face-a"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"queued", "running", "cancelled"} {
		candidateID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(`UPDATE clustering_runs SET status = ? WHERE id = ?`, status, candidateID); err != nil {
			t.Fatal(err)
		}
		comparison, err := CompareRuns(context.Background(), database, baseID, candidateID)
		if err != nil {
			t.Fatal(err)
		}
		if len(comparison.Warnings) == 0 {
			t.Fatalf("status %s produced no warnings", status)
		}
	}
}

func TestCompareRunsAllowsActiveAndSupersededStatuses(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	makeCompleted := func() string {
		runID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a"})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.PersistResult(context.Background(), runID, Result{Clusters: []Cluster{{Key: "a", FaceIDs: []string{"face-a"}}}}); err != nil {
			t.Fatal(err)
		}
		return runID
	}
	baseID := makeCompleted()
	for _, status := range []string{"active", "superseded"} {
		candidateID := makeCompleted()
		if _, err := database.Exec(`UPDATE clustering_runs SET status = ? WHERE id = ?`, status, candidateID); err != nil {
			t.Fatal(err)
		}
		comparison, err := CompareRuns(context.Background(), database, baseID, candidateID)
		if err != nil {
			t.Fatal(err)
		}
		if len(comparison.Warnings) != 0 {
			t.Fatalf("status %s warnings = %v", status, comparison.Warnings)
		}
	}
}

func TestCompareRunsIgnoresCurrentAssignmentAndDispositionChanges(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	baseID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), baseID, Result{Clusters: []Cluster{{Key: "base", FaceIDs: []string{"face-a", "face-b"}}}}); err != nil {
		t.Fatal(err)
	}
	candidateID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), candidateID, Result{Clusters: []Cluster{{Key: "candidate", FaceIDs: []string{"face-a", "face-b"}}}}); err != nil {
		t.Fatal(err)
	}
	before, err := CompareRuns(context.Background(), database, baseID, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`INSERT INTO assignment_events (id, face_id, new_state, actor_type, action, created_at) VALUES ('current-event', 'face-a', 'unknown', 'user', 'test', CURRENT_TIMESTAMP); INSERT INTO current_face_assignments (face_id, state, event_id, updated_at) VALUES ('face-a', 'unknown', 'current-event', CURRENT_TIMESTAMP); INSERT INTO face_disposition_events (id, face_id, disposition, active, created_at) VALUES ('disposition-event', 'face-a', 'dont-track', 1, CURRENT_TIMESTAMP); INSERT INTO current_face_dispositions (face_id, disposition, event_id, updated_at) VALUES ('face-a', 'dont-track', 'disposition-event', CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	after, err := CompareRuns(context.Background(), database, baseID, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("historical comparison changed with current state: before=%+v after=%+v", before, after)
	}
}
