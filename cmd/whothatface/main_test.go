package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/weisnobody/whothatface/internal/clustering"
	"github.com/weisnobody/whothatface/internal/db"
	"github.com/weisnobody/whothatface/internal/jobs"
)

func TestHelpListsCommandsWithoutOpeningDatabase(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"help"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Usage: whothatface", "collection", "cluster", "Global options", "help <command>"} {
		if !strings.Contains(output.String(), text) {
			t.Errorf("help output is missing %q", text)
		}
	}
}

func TestRenderComparisonFormats(t *testing.T) {
	comparison := clustering.Comparison{
		CommonFaces: 1, Warnings: []string{"input face sets differ"},
		ClusterOverlaps:       []clustering.ClusterOverlap{{BaseClusterKey: "a", CompClusterKey: "b", BaseClusterID: "base-id", CompClusterID: "comp-id", Faces: 1, Jaccard: 1, BaseFaces: 1, CompFaces: 1, Result: "changed"}},
		ProposedPersonChanges: []clustering.ProposedPersonChange{{BaseClusterKey: "a", CompClusterKey: "b", BasePersonID: "p1", CompPersonID: "p2", Faces: 1}},
		Movements:             []clustering.FaceMovement{{FaceID: "face-1", SourceClusterKey: "a", DestinationClusterKey: "b", SourceSize: 1, DestinationSize: 1, Classification: "moved"}},
	}
	var textOutput bytes.Buffer
	if err := renderComparison(&textOutput, "text", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"Compatibility warnings:", "Cluster Overlaps", "Proposed-person changes", "Face movement", "Stat", "---", "face-1", "input face sets differ", "  Stat", "Result"} {
		if !strings.Contains(textOutput.String(), value) {
			t.Fatalf("text output missing %q: %s", value, textOutput.String())
		}
	}
	var jsonOutput bytes.Buffer
	if err := renderComparison(&jsonOutput, "json", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"cluster_overlaps", "proposed_person_changes", "face_movements", "compatibility_warnings", "base_cluster_id", "comp_cluster_id", "result", "changed"} {
		if !strings.Contains(jsonOutput.String(), `"`+value+`"`) {
			t.Fatalf("JSON output missing %q: %s", value, jsonOutput.String())
		}
	}
	var grouped map[string]json.RawMessage
	if err := json.Unmarshal(jsonOutput.Bytes(), &grouped); err != nil {
		t.Fatal(err)
	}
	var report map[string]json.RawMessage
	if err := json.Unmarshal(grouped["result"], &report); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"runs", "overview", "comparison", "size_distribution", "cluster_overlaps", "proposed_person_changes", "face_movements"} {
		if _, ok := report[value]; !ok {
			t.Fatalf("grouped JSON missing %q: %s", value, jsonOutput.String())
		}
	}
	var overview map[string]json.RawMessage
	if err := json.Unmarshal(report["overview"], &overview); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"faces_only_in_base", "faces_only_in_comp", "face_change_same_clusters", "face_change_partial_clusters", "face_change_extra_clusters", "face_change_changed_clusters"} {
		if _, ok := overview[value]; !ok {
			t.Fatalf("JSON overview missing %q", value)
		}
	}
	orderedFields := []string{"\"runs\"", "\"overview\"", "\"comparison\"", "\"size_distribution\"", "\"cluster_overlaps\"", "\"proposed_person_changes\"", "\"face_movements\""}
	last := -1
	for _, field := range orderedFields {
		position := strings.Index(jsonOutput.String(), field)
		if position <= last {
			t.Fatalf("JSON field order is incorrect for %s", field)
		}
		last = position
	}
	var csvOutput bytes.Buffer
	if err := renderComparison(&csvOutput, "csv", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"record_type", "summary", "warning", "cluster_overlap", "proposed_person_change", "face_movement", "base_cluster_id", "comp_cluster_id", "result", "changed"} {
		if !strings.Contains(csvOutput.String(), value) {
			t.Fatalf("CSV output missing %q: %s", value, csvOutput.String())
		}
	}
	parsedCSV, err := csv.NewReader(bytes.NewReader(csvOutput.Bytes())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for index, row := range parsedCSV {
		if len(row) != len(parsedCSV[0]) {
			t.Fatalf("CSV row %d has %d fields, want %d", index, len(row), len(parsedCSV[0]))
		}
	}
	headerIndex := map[string]int{}
	for index, name := range parsedCSV[0] {
		headerIndex[name] = index
	}
	for _, row := range parsedCSV[1:] {
		if row[0] == "cluster_overlap" && (row[headerIndex["base_cluster_id"]] != "base-id" || row[headerIndex["comp_cluster_id"]] != "comp-id" || row[headerIndex["result"]] != "changed") {
			t.Fatalf("CSV cluster IDs = %v", row)
		}
	}
	var markdownOutput bytes.Buffer
	if err := renderComparison(&markdownOutput, "markdown", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"# Cluster comparison", "## Overview", "| Stat | Amount |", "## Cluster Overlaps", "| Base Cluster | Comp Cluster | Faces | Jaccard | Faces | Comp | People | Comp |"} {
		if !strings.Contains(markdownOutput.String(), value) {
			t.Fatalf("Markdown output missing %q: %s", value, markdownOutput.String())
		}
	}
	if displayPerson("123456789", "") != "23456789" || displayPerson("id", "Alice") != "Alice" || displayPerson("", "") != "None" {
		t.Fatal("person display formatting is incorrect")
	}
	var output bytes.Buffer
	if err := renderComparison(&output, "invalid", comparison); err == nil {
		t.Fatal("invalid format succeeded")
	}
}

func TestComparisonLayoutAndSummaryCoverage(t *testing.T) {
	comparison := clustering.Comparison{
		BaseClusterSizeDistribution:      map[int]int{1: 0, 2: 3},
		CandidateClusterSizeDistribution: map[int]int{1: 2, 3: 0},
		InputFaceCounts:                  map[string]int{"base": 3, "candidate": 2},
	}
	rows := sizeDistributionRows(comparison)
	if len(rows) != 3 || rows[0][0] != "1" || rows[0][1] != "" || rows[0][2] != "2" || rows[2][0] != "3" || rows[2][2] != "" {
		t.Fatalf("size distribution rows = %#v", rows)
	}
	var textOutput bytes.Buffer
	if err := renderComparison(&textOutput, "text", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"  Stat", "Face change same", "Face change partial", "Face change extra", "Face change changed", "Size Distribution\n  Faces", "  Base Cluster  Comp Cluster  Faces  Jaccard  Faces  Comp  People  Comp  Result", "  Base Cluster  Comp Cluster  Person  Comp  Faces  Same  Partial  Extra  Changed  Base  Comp", "  Face  Base Cluster  Comp Cluster  Faces  Comp  Class  Person  Comp"} {
		if !strings.Contains(textOutput.String(), value) {
			t.Fatalf("text output missing %q:\n%s", value, textOutput.String())
		}
	}
	if !strings.Contains(textOutput.String(), "  Total faces               0") {
		t.Fatalf("numeric text columns are not right-aligned:\n%s", textOutput.String())
	}
	var markdownOutput bytes.Buffer
	if err := renderComparison(&markdownOutput, "markdown", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"Total faces", "Avg purity", "Multi-user clusters", "Size Distribution", "Cluster Overlaps", "Proposed-person changes", "Face movement"} {
		if !strings.Contains(textOutput.String(), value) || !strings.Contains(markdownOutput.String(), value) {
			t.Fatalf("text/Markdown metric parity missing %q", value)
		}
	}
	var csvOutput bytes.Buffer
	if err := renderComparison(&csvOutput, "csv", comparison); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"average_purity", "average_consistency", "average_connectivity", "multi_provisional_clusters", "cluster_size_1", "comp_cluster_key"} {
		if !strings.Contains(csvOutput.String(), value) {
			t.Fatalf("CSV output missing %q:\n%s", value, csvOutput.String())
		}
	}
}

func TestClusterRunCLIValidatesOverridesAndDefaultsToDryRun(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.json")
	configData, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(ctx, []string{"--config", configPath, "cluster", "run", "--algorithm-version", "invalid"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("invalid algorithm version accepted")
	}
	if err := run(ctx, []string{"--config", configPath, "cluster", "run", "--clustering-k", "0"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("zero clustering k accepted")
	}
	var output bytes.Buffer
	if err := run(ctx, []string{"--config", configPath, "--json", "cluster", "run"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `"dry_run": true`) {
		t.Fatalf("default CLI output = %s", output.String())
	}
	if err := run(ctx, []string{"--config", configPath, "cluster", "run", "--algorithm-version", "mutual-knn-v2-anchor-safe", "--clustering-k", "10"}, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	database, err = db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var algorithm string
	var k int
	if err := database.QueryRow(`SELECT algorithm_version, k FROM clustering_runs ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&algorithm, &k); err != nil {
		t.Fatal(err)
	}
	if algorithm != "mutual-knn-v2-anchor-safe" || k != 10 {
		t.Fatalf("override metadata = %s/%d", algorithm, k)
	}
}

func TestWorkerClusteringUsesGlobalConfiguration(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "worker.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	runID, err := runWorkerClustering(ctx, database, clustering.Config{AlgorithmVersion: clustering.AlgorithmMutualKNNV2AnchorSafe, K: 7, SimilarityThreshold: .45})
	if err != nil {
		t.Fatal(err)
	}
	var algorithm string
	var k int
	var status string
	if err := database.QueryRow(`SELECT algorithm_version, k, status FROM clustering_runs WHERE id = ?`, runID).Scan(&algorithm, &k, &status); err != nil {
		t.Fatal(err)
	}
	if algorithm != clustering.AlgorithmMutualKNNV2AnchorSafe || k != 7 || status != "active" {
		t.Fatalf("worker run metadata = %s/%d/%s", algorithm, k, status)
	}
}

func TestHelpFlagWithoutCommandListsCommands(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"--help"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Usage: whothatface", "collection", "Global options"} {
		if !strings.Contains(output.String(), text) {
			t.Errorf("help output is missing %q: %s", text, output.String())
		}
	}
}

func TestHasApprovedReferences(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "catalog.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	hasReferences, err := hasApprovedReferences(ctx, database, "person-1")
	if err != nil {
		t.Fatal(err)
	}
	if hasReferences {
		t.Fatal("person without references reported as having approved references")
	}

	if _, err := database.ExecContext(ctx, `
		INSERT INTO pipelines (id, model_family, model_version, model_checksums_json, detector_config_json, preprocessing_config_json, embedding_dimension, embedding_dtype, normalization, execution_provider, dependency_versions_json, created_at)
		VALUES ('pipeline-1', 'test', 'test', '{}', '{}', '{}', 1, 'float32', 'l2', 'cpu', '{}', CURRENT_TIMESTAMP);
		INSERT INTO photo_assets (id, content_sha256, byte_size, media_kind, created_at, updated_at)
		VALUES ('asset-1', 'hash-1', 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO analyses (id, asset_id, pipeline_id, status, created_at)
		VALUES ('analysis-1', 'asset-1', 'pipeline-1', 'completed', CURRENT_TIMESTAMP);
		INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, created_at)
		VALUES ('face-1', 'analysis-1', 0, 0, 0, 1, 1, CURRENT_TIMESTAMP);
		INSERT INTO people (id, created_at, updated_at) VALUES ('person-1', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO reference_selection_events (id, face_id, person_id, reference, created_at)
		VALUES ('event-1', 'face-1', 'person-1', 0, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO current_face_references (face_id, person_id, reference, event_id, updated_at)
		VALUES ('face-1', 'person-1', 0, 'event-1', CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	hasReferences, err = hasApprovedReferences(ctx, database, "person-1")
	if err != nil {
		t.Fatal(err)
	}
	if hasReferences {
		t.Fatal("non-reference row reported as an approved reference")
	}

	if _, err := database.ExecContext(ctx, `UPDATE current_face_references SET reference = 1 WHERE person_id = 'person-1'`); err != nil {
		t.Fatal(err)
	}
	hasReferences, err = hasApprovedReferences(ctx, database, "person-1")
	if err != nil {
		t.Fatal(err)
	}
	if !hasReferences {
		t.Fatal("approved reference was not detected")
	}
}

func TestLastReferenceDiscoveryUsesMostRecentCompletedRun(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "catalog.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_events (id, action, entity_type, entity_id, new_json, created_at)
		VALUES ('discovery-failed', 'reference-discovery', 'job', 'job-1', '{"status":"failed"}', '2026-10-12T10:00:00Z');
		INSERT INTO audit_events (id, action, entity_type, entity_id, new_json, created_at)
		VALUES ('discovery-complete', 'reference-discovery', 'job', 'job-2', '{"status":"completed"}', '2026-10-12T11:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	last, err := lastReferenceDiscovery(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	if last == nil || last.UTC().Format(time.RFC3339) != "2026-10-12T11:00:00Z" {
		t.Fatalf("last discovery = %v, want 2026-10-12T11:00:00Z", last)
	}
}

func TestCommandHelpIncludesUsageParametersAndDescription(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"help", "face"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Usage: whothatface face", "Inspect or change", "--face-id", "--yes"} {
		if !strings.Contains(output.String(), text) {
			t.Errorf("face help output is missing %q", text)
		}
	}
}

func TestHelpFlagCanSelectACommandWithoutOpeningDatabase(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"--help", "search"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Usage: whothatface search") {
		t.Fatalf("unexpected help output: %s", output.String())
	}
}

func TestRestoreRequiresExplicitConfirmation(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	data, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": filepath.Join(dir, "catalog.sqlite3")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"--config", configPath, "restore", "--input", filepath.Join(dir, "backup.bak")}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected restore confirmation error")
	}
}

func TestExportModesProduceVersionedFiles(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	database.Close()
	configPath := filepath.Join(dir, "config.json")
	data, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath, "export_root": dir})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"metadata", "assignments", "embeddings"} {
		outputPath := filepath.Join(dir, kind+".json")
		var output bytes.Buffer
		if err := run(ctx, []string{"--config", configPath, "--json", "export", kind, "--output", outputPath}, &output, &output); err != nil {
			t.Fatalf("export %s: %v", kind, err)
		}
		var envelopeValue struct {
			Result struct {
				Kind string `json:"kind"`
			} `json:"result"`
		}
		if err := json.Unmarshal(output.Bytes(), &envelopeValue); err != nil {
			t.Fatal(err)
		}
		if envelopeValue.Result.Kind != kind {
			t.Fatalf("export kind = %q, want %q", envelopeValue.Result.Kind, kind)
		}
		if _, err := os.Stat(outputPath); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPeopleExportFiltersFacesAndPreservesActualCounts(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.ExecContext(ctx, `
		INSERT INTO collections (id, name, root_path, created_at, updated_at) VALUES ('collection-1', 'Vacation', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO photo_assets (id, content_sha256, byte_size, media_kind, created_at, updated_at) VALUES ('asset-1', 'hash-1', 1, 'still', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO photo_paths (id, collection_id, asset_id, relative_path, first_seen_at, last_seen_at, file_size, media_kind) VALUES ('path-1', 'collection-1', 'asset-1', '2026/beach.jpg', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 'still');
		INSERT INTO photo_paths (id, collection_id, asset_id, relative_path, first_seen_at, last_seen_at, missing_at, file_size, media_kind) VALUES ('path-2', 'collection-1', 'asset-1', '2025/beach.jpg', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 'still');
		INSERT INTO pipelines (id, model_family, model_version, model_checksums_json, detector_config_json, preprocessing_config_json, embedding_dimension, embedding_dtype, normalization, execution_provider, dependency_versions_json, created_at) VALUES ('pipeline-1', 'test', 'test', '{}', '{}', '{}', 1, 'float32', 'l2', 'cpu', '{}', CURRENT_TIMESTAMP);
		INSERT INTO analyses (id, asset_id, pipeline_id, status, created_at, completed_at) VALUES ('analysis-1', 'asset-1', 'pipeline-1', 'completed', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO faces (id, analysis_id, face_index, box_left, box_top, box_right, box_bottom, detection_confidence, quality, created_at) VALUES
			('face-1', 'analysis-1', 0, 0, 0, 1, 1, 0.9, 0.8, CURRENT_TIMESTAMP),
			('face-2', 'analysis-1', 1, 0, 0, 1, 1, 0.8, 0.7, CURRENT_TIMESTAMP);
		INSERT INTO people (id, name, created_at, updated_at) VALUES ('person-1', 'Alice', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO assignment_events (id, face_id, person_id, new_state, actor_type, action, created_at) VALUES ('event-1', 'face-1', 'person-1', 'assigned-user', 'user', 'assign', CURRENT_TIMESTAMP);
		INSERT INTO assignment_events (id, face_id, new_state, actor_type, action, created_at) VALUES ('event-2', 'face-2', 'unknown', 'user', 'assign', CURRENT_TIMESTAMP);
		INSERT INTO current_face_assignments (face_id, person_id, state, event_id, updated_at) VALUES ('face-1', 'person-1', 'assigned-user', 'event-1', CURRENT_TIMESTAMP), ('face-2', NULL, 'unknown', 'event-2', CURRENT_TIMESTAMP);
		INSERT INTO face_disposition_events (id, face_id, disposition, active, created_at) VALUES ('disposition-1', 'face-2', 'dont-track', 1, CURRENT_TIMESTAMP);
		INSERT INTO current_face_dispositions (face_id, disposition, event_id, updated_at) VALUES ('face-2', 'dont-track', 'disposition-1', CURRENT_TIMESTAMP);`, filepath.Join(dir, "photos"))
	if err != nil {
		database.Close()
		t.Fatal(err)
	}
	database.Close()
	configPath := filepath.Join(dir, "config.json")
	configData, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(ctx, []string{"--config", configPath, "export", "people", "collection", "--collection-id", "collection-1", "--format", "json"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Counts struct {
			ActualFaces   int `json:"actual_faces"`
			ExportedFaces int `json:"exported_faces"`
		} `json:"counts"`
		Collections []struct {
			Photos []struct {
				FaceCount           int `json:"face_count"`
				FaceCountAll        int `json:"face_count_all"`
				FaceCountNotTracked int `json:"face_count_not_tracked"`
				FaceCountNoName     int `json:"face_count_no_name"`
				Faces               []struct {
					PersonName string `json:"person_name"`
					HasName    bool   `json:"has_name"`
				} `json:"faces"`
			} `json:"photos"`
		} `json:"collections"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Counts.ActualFaces != 2 || result.Counts.ExportedFaces != 1 {
		t.Fatalf("counts = %+v, want actual 2/exported 1", result.Counts)
	}
	if len(result.Collections) != 1 || len(result.Collections[0].Photos) != 1 || result.Collections[0].Photos[0].FaceCount != 1 || result.Collections[0].Photos[0].FaceCountAll != 2 || result.Collections[0].Photos[0].FaceCountNotTracked != 1 || result.Collections[0].Photos[0].FaceCountNoName != 1 {
		t.Fatalf("unexpected hierarchy: %+v", result.Collections)
	}
	if len(result.Collections[0].Photos[0].Faces) != 1 || result.Collections[0].Photos[0].Faces[0].PersonName != "Alice" {
		t.Fatalf("unexpected exported faces: %+v", result.Collections[0].Photos[0].Faces)
	}
	output.Reset()
	if err := run(ctx, []string{"--config", configPath, "export", "people", "collection", "--collection-id", "collection-1", "--include-unassigned", "--include-dont-track", "--format", "csv"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(output.String(), "\n"); lines != 3 {
		t.Fatalf("CSV lines = %d, want header plus two faces: %s", lines, output.String())
	}
	if !strings.Contains(output.String(), "Face:Unknown") {
		t.Fatalf("unknown face tag missing from export: %s", output.String())
	}
	output.Reset()
	if err := run(ctx, []string{"--config", configPath, "export", "people", "collection", "--collection-id", "collection-1", "--include-unassigned", "--include-missing", "--include-dont-track", "--format", "csv"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(output.String(), "\n"); lines != 5 {
		t.Fatalf("missing/duplicate CSV lines = %d, want header plus four faces: %s", lines, output.String())
	}
	output.Reset()
	if err := run(ctx, []string{"--config", configPath, "export", "people", "photo", "--collection-id", "collection-1", "--photo", "2025/beach.jpg", "--include-missing", "--include-dont-track", "--format", "json"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	var photoResult struct {
		Collections []struct {
			Photos []struct {
				RelativePath string `json:"relative_path"`
			} `json:"photos"`
		} `json:"collections"`
	}
	if err := json.Unmarshal(output.Bytes(), &photoResult); err != nil {
		t.Fatal(err)
	}
	if len(photoResult.Collections) != 1 || len(photoResult.Collections[0].Photos) != 1 || photoResult.Collections[0].Photos[0].RelativePath != "2025/beach.jpg" {
		t.Fatalf("photo scope result = %+v", photoResult)
	}
}

func TestPeopleExportValidationIncludesUsage(t *testing.T) {
	for _, test := range []struct {
		name    string
		message string
		scope   string
		want    []string
	}{
		{name: "missing collection", message: "export people collection requires --collection-id", scope: "collection", want: []string{"Usage: whothatface export people collection", "--collection-id ID", "--format columns|csv|json"}},
		{name: "invalid format", message: "--format must be columns, csv, or json", scope: "photo", want: []string{"Usage: whothatface export people photo", "--collection-id ID --photo RELATIVE_PATH", "--pretty"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := peopleExportUsageError(test.message, test.scope)
			for _, value := range test.want {
				if !strings.Contains(err.Error(), value) {
					t.Errorf("usage error is missing %q: %s", value, err)
				}
			}
		})
	}
}

func TestPeopleExportFiltersDontTrackFaces(t *testing.T) {
	for _, test := range []struct {
		name, assignment       string
		tracked, include, want bool
	}{
		{name: "excluded by default", assignment: "assigned-user", tracked: true, want: false},
		{name: "included explicitly", assignment: "assigned-user", tracked: true, include: true, want: true},
		{name: "ordinary face", assignment: "assigned-user", want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := includePeopleExportFace(true, test.assignment, test.tracked, false, peopleExportOptions{IncludeDontTrack: test.include})
			if got != test.want {
				t.Fatalf("includePeopleExportFace() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPeopleExportOmitsAmbiguousAndFalseDetectionFaces(t *testing.T) {
	for _, test := range []struct {
		assignment, disposition string
		wantOmit                bool
	}{
		{assignment: "ambiguous", wantOmit: true},
		{disposition: "false-detection", wantOmit: true},
		{assignment: "unknown", wantOmit: false},
		{assignment: "assigned-user", disposition: "incorrect-assignment", wantOmit: false},
	} {
		if got := omitPeopleExportFace(test.assignment, test.disposition); got != test.wantOmit {
			t.Fatalf("omitPeopleExportFace(%q, %q) = %v, want %v", test.assignment, test.disposition, got, test.wantOmit)
		}
	}
}

func TestPeopleExportRenderingAndFileSafety(t *testing.T) {
	faceNumber := 2
	confidence, margin, consistency := 0.91, 0.12, 0.84
	collections := []peopleExportCollection{{
		ID: "collection-1", Name: "Vacation", RootPath: "/photos/vacation", Photos: []peopleExportPhoto{
			{CollectionID: "collection-1", PhotoPathID: "path-empty", RelativePath: "empty.jpg", FaceCount: 0},
			{CollectionID: "collection-1", PhotoPathID: "path-face", RelativePath: "face.jpg", FaceCount: 1, FaceCountAll: 2, FaceCountNotTracked: 1, FaceCountNoName: 1, Faces: []peopleExportFace{{
				FaceID: "face-1", FaceNumber: &faceNumber, PersonID: "person-1", PersonName: "Alice", HasName: true, IsNotTracked: false, Assignment: "assigned-user",
				Confidence: &confidence, Margin: &margin, Consistency: &consistency, ClusterInfo: "Alice", ClusterID: "cluster-1",
			}}},
		},
	}}
	query := map[string]any{"scope": "collection"}

	columns, err := renderPeopleExport(collections, peopleExportOptions{Format: "columns"}, query, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(columns), "\n"); lines != 3 {
		t.Fatalf("columns lines = %d, want header plus two photos: %s", lines, columns)
	}

	csvData, err := renderPeopleExport(collections, peopleExportOptions{Format: "csv"}, query, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(csvData), "\n"); lines != 3 {
		t.Fatalf("CSV lines = %d, want header plus two photos: %s", lines, csvData)
	}

	jsonData, err := renderPeopleExport(collections, peopleExportOptions{Format: "json", Pretty: true}, query, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsonData), "\n  \"format\"") {
		t.Fatalf("pretty JSON was not indented: %s", jsonData)
	}
	var withoutScores map[string]any
	if err := json.Unmarshal(jsonData, &withoutScores); err != nil {
		t.Fatal(err)
	}
	if withoutScores["format_version"] != "1" {
		t.Fatalf("format version = %v, want 1", withoutScores["format_version"])
	}
	if !strings.Contains(string(jsonData), `"root_path": "/photos/vacation"`) {
		t.Fatalf("collection root path missing: %s", jsonData)
	}

	withScores, err := renderPeopleExport(collections, peopleExportOptions{Format: "json", Scores: true, WithIDs: true}, query, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(withScores), `"confidence":0.91`) || !strings.Contains(string(withScores), `"cluster_id":"cluster-1"`) {
		t.Fatalf("JSON scores or IDs missing: %s", withScores)
	}
	if !strings.Contains(string(jsonData), `"face_count_all": 2`) || !strings.Contains(string(jsonData), `"face_count_not_tracked": 1`) || !strings.Contains(string(jsonData), `"face_count_no_name": 1`) || !strings.Contains(string(jsonData), `"has_name": true`) || !strings.Contains(string(jsonData), `"is_not_tracked": false`) {
		t.Fatalf("people and face counts/flags missing: %s", jsonData)
	}
	if strings.Contains(string(jsonData), `"confidence"`) || strings.Contains(string(jsonData), `"cluster_info"`) {
		t.Fatalf("JSON scores leaked without --scores: %s", jsonData)
	}

	path := filepath.Join(t.TempDir(), "export.json")
	if err := writePeopleExport(path, false, []byte("first"), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := writePeopleExport(path, false, []byte("second"), &bytes.Buffer{}); err == nil {
		t.Fatal("expected existing output protection")
	}
	if err := writePeopleExport(path, true, []byte("second"), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "second" {
		t.Fatalf("replacement contents = %q, want second", data)
	}
}

func TestScanRetryResumesPersistedItemsAndEnqueuesAnalysis(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	root := filepath.Join(dir, "photos")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `INSERT INTO collections (id, name, root_path, created_at, updated_at) VALUES ('collection-scan', 'Photos', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, root); err != nil {
		database.Close()
		t.Fatal(err)
	}
	database.Close()
	configPath := filepath.Join(dir, "config.json")
	data, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(ctx, []string{"--config", configPath, "scan", "--collection-id", "collection-scan"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	database, err = db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	var runID string
	if err := database.QueryRowContext(ctx, `SELECT id FROM scan_runs WHERE collection_id = 'collection-scan' ORDER BY created_at DESC LIMIT 1`).Scan(&runID); err != nil {
		database.Close()
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE scan_runs SET status = 'completed-with-errors' WHERE id = ?`, runID); err != nil {
		database.Close()
		t.Fatal(err)
	}
	database.Close()
	if err := os.Remove(filepath.Join(root, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := run(ctx, []string{"--config", configPath, "scan", "retry", runID}, &output, &output); err != nil {
		t.Fatal(err)
	}
	database, err = db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var status string
	if err := database.QueryRowContext(ctx, `SELECT status FROM scan_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("scan status = %q, want completed", status)
	}
	var missing int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM scan_items WHERE scan_run_id = ? AND status = 'unsupported'`, runID).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 1 {
		t.Fatalf("persisted scan item count = %d, want 1", missing)
	}
	var activePaths int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM photo_paths WHERE collection_id = 'collection-scan' AND missing_at IS NULL`).Scan(&activePaths); err != nil {
		t.Fatal(err)
	}
	if activePaths != 0 {
		t.Fatalf("active paths = %d, want 0 after removal", activePaths)
	}
	var jobsCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE kind = 'analysis'`).Scan(&jobsCount); err != nil {
		t.Fatal(err)
	}
	if jobsCount != 2 {
		t.Fatalf("analysis jobs = %d, want initial and retry jobs", jobsCount)
	}
}

func TestReadOnlyCLIListsJobsDuringWorkerWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transaction.ExecContext(ctx, `INSERT INTO jobs (id, kind, priority, status, payload_json, created_at) VALUES ('worker-job', 'analysis', 1, 'running', '{}', CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.json")
	configData, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	var wait sync.WaitGroup
	wait.Add(1)
	var runErr error
	go func() {
		defer wait.Done()
		runErr = run(ctx, []string{"--config", configPath, "job", "list"}, &output, &output)
	}()
	wait.Wait()
	if err := transaction.Rollback(); err != nil {
		t.Fatal(err)
	}
	if runErr != nil {
		t.Fatalf("read-only job list failed during worker write: %v", runErr)
	}
}

func TestReadOnlyListCommands(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	database.Close()
	configPath := filepath.Join(dir, "config.json")
	configData, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}
	commands := [][]string{
		{"collection", "list"},
		{"pipeline", "list"},
		{"account", "list"},
		{"people", "list"},
		{"face", "list"},
		{"cluster", "list"},
		{"cluster", "run", "list"},
		{"audit", "list"},
	}
	for _, command := range commands {
		var output bytes.Buffer
		args := append([]string{"--config", configPath, "--json"}, command...)
		if err := run(ctx, args, &output, &output); err != nil {
			t.Fatalf("%v failed: %v", command, err)
		}
	}
}

func TestListCommandsSupportZeroBasedPagination(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "catalog.sqlite3")
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"A", "B", "C"} {
		if _, err := database.ExecContext(ctx, `INSERT INTO people (id, name, created_at, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, fmt.Sprintf("person-%d", index), name); err != nil {
			database.Close()
			t.Fatal(err)
		}
	}
	database.Close()
	configPath := filepath.Join(dir, "config.json")
	configData, err := json.Marshal(map[string]string{"runtime_data_root": dir, "database_path": databasePath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, configData, 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(ctx, []string{"--config", configPath, "people", "list", "--limit", "1", "--page", "1"}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "\tB\n") || strings.Contains(output.String(), "\tA\n") || strings.Contains(output.String(), "\tC\n") {
		t.Fatalf("unexpected paginated output: %q", output.String())
	}
}

func TestJobStatusReportsProgressAndEstimate(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "jobs.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	started := time.Now().UTC().Add(-10 * time.Second).Format(time.RFC3339Nano)
	if _, err := database.ExecContext(ctx, `INSERT INTO jobs (id, kind, status, payload_json, started_at, created_at) VALUES ('job-status', 'analysis', 'running', '{}', ?, ?)`, started, started); err != nil {
		t.Fatal(err)
	}
	for index, status := range []string{"completed", "completed", "running", "failed"} {
		if _, err := database.ExecContext(ctx, `INSERT INTO job_items (id, job_id, item_key, status, updated_at) VALUES (?, 'job-status', ?, ?, ?)`, fmt.Sprintf("item-%d", index), fmt.Sprintf("asset-%d", index), status, started); err != nil {
			t.Fatal(err)
		}
	}
	report, err := currentJobStatus(ctx, jobs.NewStore(database), "job-status")
	if err != nil {
		t.Fatal(err)
	}
	if report.ItemsCompleted != 2 || report.ItemsProcessed != 3 || report.ItemsRemaining != 1 || report.FailedItems != 1 || report.PercentageComplete != 75 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.CurrentItem == nil || *report.CurrentItem != "asset-2" || report.EstimatedTimeRemaining == nil {
		t.Fatalf("missing current item or estimate: %+v", report)
	}
}
