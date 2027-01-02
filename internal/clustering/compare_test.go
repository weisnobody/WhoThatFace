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
	if comparison.SameClusters != 1 || comparison.NewClusters != 0 || comparison.NotUsedClusters != 0 || comparison.ClustersOut != 1 || comparison.ClustersIn != 0 || comparison.ClustersSame != 0 {
		t.Fatalf("cluster reuse metrics = %+v", comparison)
	}
	if comparison.FaceChangePartial != 2 || comparison.FaceChangeSame != 0 || comparison.FaceChangeExtra != 0 || comparison.FaceChangeChanged != 0 || comparison.ClusterOverlaps[0].Result != "partial" {
		t.Fatalf("face change results = %+v", comparison)
	}
	if len(comparison.ProposedPersonChanges) != 2 {
		t.Fatalf("proposed changes = %+v", comparison.ProposedPersonChanges)
	}
	if len(comparison.ClusterOverlaps) != 2 || comparison.ClusterOverlaps[0].CompClusterKey != "candidate-a" || comparison.ClusterOverlaps[1].CompClusterKey != "candidate-b" {
		t.Fatalf("overlap sort = %+v", comparison.ClusterOverlaps)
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

func TestCompareRunsDoesNotTreatPartialInputOverlapAsExactSame(t *testing.T) {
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
	compID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), compID, Result{Clusters: []Cluster{{Key: "comp", FaceIDs: []string{"face-a"}}}}); err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareRuns(context.Background(), database, baseID, compID)
	if err != nil {
		t.Fatal(err)
	}
	if comparison.ClustersSame != 0 || len(comparison.ClusterOverlaps) != 1 {
		t.Fatalf("partial input overlap was treated as exact same: %+v", comparison)
	}
}

func TestCompareRunsSortsOverlapsByDescendingFaceCounts(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	if _, err := database.Exec(`INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, created_at) SELECT 'face-c', analysis_id, 1, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, CURRENT_TIMESTAMP FROM faces WHERE id = 'face-a'; INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, created_at) SELECT 'face-d', analysis_id, 1, box_left, box_top, box_right, box_bottom, embedding, embedding_dimension, embedding_dtype, embedding_normalized, CURRENT_TIMESTAMP FROM faces WHERE id = 'face-b'`); err != nil {
		t.Fatal(err)
	}
	baseID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b", "face-c", "face-d"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), baseID, Result{Clusters: []Cluster{{Key: "base", FaceIDs: []string{"face-a", "face-b", "face-c"}}, {Key: "base-small", FaceIDs: []string{"face-d"}}}}); err != nil {
		t.Fatal(err)
	}
	compID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b", "face-c", "face-d"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PersistResult(context.Background(), compID, Result{Clusters: []Cluster{{Key: "comp-wide", FaceIDs: []string{"face-a", "face-b"}}, {Key: "comp-single", FaceIDs: []string{"face-c"}}, {Key: "comp-same", FaceIDs: []string{"face-d"}}}}); err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareRuns(context.Background(), database, baseID, compID)
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.ClusterOverlaps) != 2 || comparison.ClusterOverlaps[0].CompClusterKey != "comp-wide" || comparison.ClusterOverlaps[1].CompClusterKey != "comp-single" {
		t.Fatalf("overlap order = %+v", comparison.ClusterOverlaps)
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
	if identical.ClustersSame != 1 || len(identical.ClusterOverlaps) != 0 || len(identical.Movements) != 0 {
		t.Fatalf("default detail filtering = %+v", identical)
	}
	if identical.FaceChangeSame != 1 || identical.FaceChangePartial != 0 || identical.FaceChangeExtra != 0 || identical.FaceChangeChanged != 0 {
		t.Fatalf("identical face change results = %+v", identical)
	}
	full, err := CompareRunsWithOptions(context.Background(), database, identicalBase, identicalCandidate, ComparisonOptions{FullList: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(full.ClusterOverlaps) != 1 || len(full.Movements) != 2 {
		t.Fatalf("full detail output = %+v", full)
	}
	if full.Movements[0].Person.Base != nil || full.Movements[0].Person.Comp != nil {
		t.Fatalf("unlinked historical assignments should remain absent: %+v", full.Movements[0].Person)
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
	if merged.SameClusters != 2 || merged.NewClusters != 0 || merged.NotUsedClusters != 0 || merged.ClustersOut != 0 || merged.ClustersIn != 1 {
		t.Fatalf("merge reuse metrics = %+v", merged)
	}
	if merged.FaceChangeExtra != 2 || merged.ClusterOverlaps[0].Result != "extra" {
		t.Fatalf("merge face change results = %+v", merged)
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

func TestCompareRunsUsesHistoricalRunLinkedAssignments(t *testing.T) {
	database := newProcessorTestDatabase(t)
	defer database.Close()
	store := NewRunStore(database)
	if _, err := database.Exec(`INSERT INTO people (id, name, is_provisional, created_at, updated_at) VALUES ('person-a', 'Alice', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP), ('person-b', 'Bob', 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	makeRun := func(key string) string {
		runID, err := store.CreateRun(context.Background(), DefaultConfig(), "all", []string{"face-a", "face-b"})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.PersistResult(context.Background(), runID, Result{Clusters: []Cluster{{Key: key, FaceIDs: []string{"face-a", "face-b"}}}}); err != nil {
			t.Fatal(err)
		}
		return runID
	}
	baseID, candidateID := makeRun("base"), makeRun("comp")
	if _, err := database.Exec(`INSERT INTO assignment_events (id, face_id, person_id, new_state, actor_type, action, clustering_run_id, created_at) VALUES ('base-a', 'face-a', 'person-a', 'assigned-user', 'user', 'test', ?, '2026-01-01T00:00:00Z'), ('base-a-later', 'face-a', 'person-b', 'assigned-system', 'system', 'test', ?, '2026-01-01T00:01:00Z'), ('base-b', 'face-b', 'person-a', 'provisional', 'system', 'test', ?, '2026-01-01T00:00:00Z'), ('comp-a', 'face-a', 'person-a', 'assigned-user', 'user', 'test', ?, '2026-01-01T00:00:00Z'), ('comp-b', 'face-b', 'person-b', 'assigned-user', 'user', 'test', ?, '2026-01-01T00:00:00Z')`, baseID, baseID, baseID, candidateID, candidateID); err != nil {
		t.Fatal(err)
	}
	comparison, err := CompareRuns(context.Background(), database, baseID, candidateID)
	if err != nil {
		t.Fatal(err)
	}
	if comparison.BaseAssignmentStats.AssignedFaces != 2 || comparison.BaseAssignmentStats.SystemFaces != 1 || comparison.BaseAssignmentStats.ProvisionalFaces != 1 || comparison.CandidateAssignmentStats.UserFaces != 2 || comparison.CandidateAssignmentStats.MultiPersonClusters != 1 {
		t.Fatalf("assignment stats = %+v", comparison)
	}
	if len(comparison.Movements) != 2 {
		t.Fatalf("assignment changes should be reported as movements: %+v", comparison.Movements)
	}
	full, err := CompareRunsWithOptions(context.Background(), database, baseID, candidateID, ComparisonOptions{FullList: true})
	if err != nil {
		t.Fatal(err)
	}
	if full.Movements[0].Person.Base == nil || full.Movements[0].Person.Comp == nil {
		t.Fatalf("movement people = %+v", full.Movements)
	}
}

func TestComparePeopleClassifiesAllCategories(t *testing.T) {
	baseSet := map[string]bool{"a": true, "b": true, "c": true, "d": true, "e": true, "f": true}
	compSet := map[string]bool{"a": true, "b": true, "c": true, "d": true, "e": true, "f": true}
	ref := func(id string) personFaces {
		return personFaces{ref: PersonRef{ID: id, Name: id}, faces: map[string]struct{}{}}
	}
	base := comparisonCluster{people: map[string]personFaces{
		"same": {ref: PersonRef{ID: "same", Name: "same"}, faces: map[string]struct{}{"a": {}, "b": {}}}, "partial": {ref: PersonRef{ID: "partial", Name: "partial"}, faces: map[string]struct{}{"a": {}, "b": {}}}, "extra": {ref: PersonRef{ID: "extra", Name: "extra"}, faces: map[string]struct{}{"a": {}}}, "changed": {ref: PersonRef{ID: "changed", Name: "changed"}, faces: map[string]struct{}{"a": {}, "b": {}}}, "base": ref("base"),
	}}
	comp := comparisonCluster{people: map[string]personFaces{
		"same": {ref: PersonRef{ID: "same", Name: "same"}, faces: map[string]struct{}{"a": {}, "b": {}}}, "partial": {ref: PersonRef{ID: "partial", Name: "partial"}, faces: map[string]struct{}{"a": {}}}, "extra": {ref: PersonRef{ID: "extra", Name: "extra"}, faces: map[string]struct{}{"a": {}, "b": {}}}, "changed": {ref: PersonRef{ID: "changed", Name: "changed"}, faces: map[string]struct{}{"a": {}, "c": {}}}, "comp": ref("comp"),
	}}
	people := comparePeople(base, comp, baseSet, compSet)
	if !reflect.DeepEqual(people.Same, []string{"same"}) || !reflect.DeepEqual(people.Partial, []string{"partial"}) || !reflect.DeepEqual(people.Extra, []string{"extra"}) || !reflect.DeepEqual(people.Changed, []string{"changed"}) || !reflect.DeepEqual(people.Base, []string{"base"}) || !reflect.DeepEqual(people.Comp, []string{"comp"}) {
		t.Fatalf("people categories = %+v", people)
	}
}

func TestProposedPersonAndPeopleCategoryRemainDistinct(t *testing.T) {
	base := comparisonCluster{key: "base", faces: map[string]struct{}{"face-a": {}}, size: 1, proposedPerson: "proposed-base", proposedPersonRef: PersonRef{ID: "proposed-base", Name: "Proposed Base"}, people: map[string]personFaces{
		"proposed-base": {ref: PersonRef{ID: "proposed-base", Name: "Proposed Base"}, faces: map[string]struct{}{"face-a": {}}},
		"assigned-base": {ref: PersonRef{ID: "assigned-base", Name: "Assigned Base"}, faces: map[string]struct{}{"face-a": {}}},
	}}
	comp := comparisonCluster{key: "comp", faces: map[string]struct{}{"face-a": {}}, size: 1, proposedPerson: "proposed-comp", proposedPersonRef: PersonRef{ID: "proposed-comp", Name: "Proposed Comp"}, people: map[string]personFaces{
		"proposed-comp": {ref: PersonRef{ID: "proposed-comp", Name: "Proposed Comp"}, faces: map[string]struct{}{"face-a": {}}},
		"assigned-base": {ref: PersonRef{ID: "assigned-base", Name: "Assigned Base"}, faces: map[string]struct{}{"face-a": {}}},
	}}
	people := comparePeople(base, comp, map[string]bool{"face-a": true}, map[string]bool{"face-a": true})
	if len(people.Same) != 1 || people.Same[0] != "Assigned Base" || len(people.Base) != 1 || people.Base[0] != "Proposed Base" || len(people.Comp) != 1 || people.Comp[0] != "Proposed Comp" {
		t.Fatalf("people categories = %+v", people)
	}
}
