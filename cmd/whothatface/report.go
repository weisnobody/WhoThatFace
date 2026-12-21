package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"io"

	"github.com/weisnobody/whothatface/internal/app"
	"github.com/weisnobody/whothatface/internal/report"
)

func reportCommand(ctx context.Context, application *app.App, args []string, jsonOutput bool, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "summary" {
		return fmt.Errorf("report requires summary")
	}
	result, format, err := buildReport(ctx, application, args[1:], jsonOutput, stderr)
	if err != nil {
		return err
	}
	return writeReport(stdout, result, format)
}

func buildReport(ctx context.Context, application *app.App, args []string, jsonOutput bool, stderr io.Writer) (report.Report, string, error) {
	flags := flag.NewFlagSet("report summary", flag.ContinueOnError)
	flags.SetOutput(stderr)
	format := flags.String("format", "text", "output format: text, json, markdown, or csv")
	collectionIDs := stringListFlag{}
	flags.Var(&collectionIDs, "collection-id", "limit to a collection; repeat or use comma-separated IDs")
	flags.Var(&collectionIDs, "collections", "limit to comma-separated collection IDs")
	totalsOnly := flags.Bool("totals-only", false, "omit collection sections")
	collectionsOnly := flags.Bool("collections-only", false, "omit totals")
	if err := flags.Parse(args); err != nil {
		return report.Report{}, "", err
	}
	if flags.NArg() != 0 {
		return report.Report{}, "", fmt.Errorf("report summary does not accept positional arguments")
	}
	if *totalsOnly && *collectionsOnly {
		return report.Report{}, "", fmt.Errorf("--totals-only cannot be combined with --collections-only")
	}
	if jsonOutput {
		*format = "json"
	}
	if *format != "text" && *format != "json" && *format != "markdown" && *format != "csv" {
		return report.Report{}, "", fmt.Errorf("--format must be text, json, markdown, or csv")
	}
	includeTotals, includeSections := true, true
	if *totalsOnly {
		includeSections = false
	}
	if *collectionsOnly {
		includeTotals = false
	}
	result, err := report.Build(ctx, application.DB, report.Options{CollectionIDs: collectionIDs, IncludeTotals: includeTotals, IncludeSections: includeSections})
	return result, *format, err
}

func writeReport(stdout io.Writer, result report.Report, format string) error {
	switch format {
	case "json":
		return writeJSON(stdout, envelope("report summary", result))
	case "markdown":
		return writeMarkdownReport(stdout, result)
	case "csv":
		return writeCSVReport(stdout, result)
	default:
		return writeTextReport(stdout, result)
	}
}

func writeTextReport(stdout io.Writer, result report.Report) error {
	fmt.Fprintf(stdout, "Summary report generated: %s\nSelected collections: %d\n", result.GeneratedAt, len(result.SelectedCollections))
	if result.ActivePipeline != nil {
		fmt.Fprintf(stdout, "Pipeline: %s %s (%s)\n", result.ActivePipeline.ModelFamily, result.ActivePipeline.ModelVersion, result.ActivePipeline.ID)
	}
	if result.Totals != nil {
		fmt.Fprintln(stdout, "\nTOTALS")
		writeTextScope(stdout, "Total", *result.Totals)
	}
	for _, collection := range result.Collections {
		fmt.Fprintf(stdout, "\nCOLLECTION: %s\n", collection.Collection.Name)
		writeTextScope(stdout, collection.Collection.Name, collection.Scope)
	}
	if result.Totals != nil {
		fmt.Fprintln(stdout, "\nCROSS-COLLECTION CLUSTERS")
		fmt.Fprintf(stdout, "Clusters by collection count: %v\nCombination counts: %v\nCross-collection clusters: %d\nFaces in cross-collection clusters: %d\n", result.CrossCollection.ClustersByCollectionCount, result.CrossCollection.CombinationCounts, result.CrossCollection.CrossCollectionClusters, result.CrossCollection.FacesInCrossCollectionClusters)
	}
	fmt.Fprintln(stdout, "\nOPERATIONAL HEALTH")
	fmt.Fprintf(stdout, "Jobs by status: %v\nJob items by status: %v\nScan runs by status: %v\nAnalyses by status: %v\nJob errors: %v\n", result.Operational.JobsByStatus, result.Operational.JobItemsByStatus, result.Operational.ScanRunsByStatus, result.Operational.AnalysesByStatus, result.Operational.JobErrorCounts)
	return nil
}

func writeTextScope(stdout io.Writer, name string, scope report.ScopeReport) {
	fmt.Fprintln(stdout, "Photos")
	fmt.Fprintf(stdout, "  paths=%d missing=%d assets=%d analyzed=%d with_faces=%d without_faces=%d faces=%d face_photo=%.1f%% avg_faces=%.2f\n", scope.Photos.PhotoPaths, scope.Photos.MissingPaths, scope.Photos.PhotoAssets, scope.Photos.AnalyzedAssets, scope.Photos.PhotosWithFaces, scope.Photos.PhotosWithoutFaces, scope.Photos.Faces, scope.Photos.FacePhotoPercentage, scope.Photos.AverageFacesPerPhoto)
	fmt.Fprintln(stdout, "Faces by assignment:", scope.Faces.AssignmentStates)
	fmt.Fprintf(stdout, "  linked=%d unlinked=%d dispositions=%v\n", scope.Faces.LinkedFaces, scope.Faces.UnlinkedFaces, scope.Faces.Dispositions)
	fmt.Fprintf(stdout, "People: records=%d with_faces=%d without_faces=%d named=%d unnamed=%d provisional=%d references=%d people_with_references=%d avg_refs=%.2f max_refs=%d multiple_clusters=%d\n", scope.People.PeopleRecords, scope.People.PeopleWithFaces, scope.People.PeopleWithoutFaces, scope.People.NamedPeople, scope.People.UnnamedPeople, scope.People.ProvisionalPeople, scope.People.ReferenceFaces, scope.People.PeopleWithReferences, scope.People.AverageReferenceFacesPerPerson, scope.People.MaximumReferenceFacesPerPerson, scope.People.PeopleInMultipleClusters)
	fmt.Fprintf(stdout, "Recognition: candidates=%d no_candidates=%d unresolved_with_candidates=%d coverage=%.1f%% avg_similarity=%.3f avg_margin=%.3f recommendations=%d possible_targets=%d\n", scope.Recognition.FacesWithCandidates, scope.Recognition.FacesWithoutCandidates, scope.Recognition.CandidateUnresolvedFaces, scope.Recognition.CandidateCoveragePercentage, scope.Recognition.AverageTopSimilarity, scope.Recognition.AverageTopMargin, scope.Recognition.ReferenceRecommendations, scope.Recognition.PossibleCandidateTargets)
	fmt.Fprintf(stdout, "Clustering: clusters=%d singleton=%d multi=%d mixed=%d faces_in_mixed=%d review_faces=%d unassigned_faces=%d largest=%d avg_size=%.2f median_size=%.2f purity=%.3f consistency=%.3f connectivity=%.3f buckets=%v\n", scope.Clustering.ActiveClusters, scope.Clustering.SingletonClusters, scope.Clustering.MultiFaceClusters, scope.Clustering.MixedClusters, scope.Clustering.FacesInMixedClusters, scope.Clustering.FacesInReviewClusters, scope.Clustering.FacesWithoutCurrentAssignment, scope.Clustering.LargestCluster, scope.Clustering.AverageClusterSize, scope.Clustering.MedianClusterSize, scope.Clustering.AveragePurity, scope.Clustering.AverageConsistency, scope.Clustering.AverageConnectivity, scope.Clustering.ClusterSizeBuckets)
	_ = name
}

func writeMarkdownReport(stdout io.Writer, result report.Report) error {
	fmt.Fprintf(stdout, "# Summary Report\n\nGenerated: `%s`\n\n", result.GeneratedAt)
	if result.Totals != nil {
		fmt.Fprintln(stdout, "## Totals")
		writeMarkdownScope(stdout, *result.Totals)
	}
	for _, collection := range result.Collections {
		fmt.Fprintf(stdout, "## %s\n\n", collection.Collection.Name)
		writeMarkdownScope(stdout, collection.Scope)
	}
	if result.Totals != nil {
		fmt.Fprintf(stdout, "## Cross-collection clusters\n\n| Metric | Value |\n|---|---:|\n| Cross-collection clusters | %d |\n| Faces in cross-collection clusters | %d |\n| Clusters by collection count | `%v` |\n| Collection combinations | `%v` |\n\n", result.CrossCollection.CrossCollectionClusters, result.CrossCollection.FacesInCrossCollectionClusters, result.CrossCollection.ClustersByCollectionCount, result.CrossCollection.CombinationCounts)
	}
	fmt.Fprintf(stdout, "## Operational health\n\n| Status group | Counts |\n|---|---|\n| Jobs | `%v` |\n| Job items | `%v` |\n| Scan runs | `%v` |\n| Analyses | `%v` |\n| Job errors | `%v` |\n", result.Operational.JobsByStatus, result.Operational.JobItemsByStatus, result.Operational.ScanRunsByStatus, result.Operational.AnalysesByStatus, result.Operational.JobErrorCounts)
	return nil
}

func writeMarkdownScope(stdout io.Writer, scope report.ScopeReport) {
	fmt.Fprintln(stdout, "| Section | Metric | Value |\n|---|---|---:|")
	rows := reportRows(scope)
	for _, row := range rows {
		fmt.Fprintf(stdout, "| %s | %s | %s |\n", row[0], row[1], row[2])
	}
	fmt.Fprintln(stdout)
}

type reportCSVRow struct{ Scope, CollectionID, Section, Metric, Value, Denominator, Percentage, Notes string }

func writeCSVReport(stdout io.Writer, result report.Report) error {
	w := csv.NewWriter(stdout)
	if err := w.Write([]string{"scope", "collection_id", "section", "metric", "value", "denominator", "percentage", "notes"}); err != nil {
		return err
	}
	if result.Totals != nil {
		writeCSVScope(w, "total", "", *result.Totals)
	}
	for _, collection := range result.Collections {
		writeCSVScope(w, "collection", collection.Collection.ID, collection.Scope)
	}
	w.Flush()
	return w.Error()
}

func writeCSVScope(w *csv.Writer, scopeName, collectionID string, scope report.ScopeReport) {
	for _, row := range reportRows(scope) {
		_ = w.Write([]string{scopeName, collectionID, row[0], row[1], row[2], "", "", ""})
	}
}

func reportRows(scope report.ScopeReport) [][3]string {
	rows := [][3]string{}
	add := func(section, metric string, value any) {
		rows = append(rows, [3]string{section, metric, fmt.Sprint(value)})
	}
	add("photos", "photo_paths", scope.Photos.PhotoPaths)
	add("photos", "missing_paths", scope.Photos.MissingPaths)
	add("photos", "photo_assets", scope.Photos.PhotoAssets)
	add("photos", "analyzed_assets", scope.Photos.AnalyzedAssets)
	add("photos", "photos_with_faces", scope.Photos.PhotosWithFaces)
	add("photos", "photos_without_faces", scope.Photos.PhotosWithoutFaces)
	add("photos", "faces", scope.Photos.Faces)
	add("photos", "face_photo_percentage", fmt.Sprintf("%.2f", scope.Photos.FacePhotoPercentage))
	add("photos", "average_faces_per_photo", fmt.Sprintf("%.3f", scope.Photos.AverageFacesPerPhoto))
	for key, value := range scope.Faces.AssignmentStates {
		add("faces", "assignment_"+key, value)
	}
	add("faces", "linked_faces", scope.Faces.LinkedFaces)
	add("faces", "unlinked_faces", scope.Faces.UnlinkedFaces)
	for key, value := range scope.Faces.Dispositions {
		add("faces", "disposition_"+key, value)
	}
	add("people", "people_records", scope.People.PeopleRecords)
	add("people", "people_with_faces", scope.People.PeopleWithFaces)
	add("people", "people_without_faces", scope.People.PeopleWithoutFaces)
	add("people", "named_people", scope.People.NamedPeople)
	add("people", "unnamed_people", scope.People.UnnamedPeople)
	add("people", "provisional_people", scope.People.ProvisionalPeople)
	add("people", "people_with_references", scope.People.PeopleWithReferences)
	add("people", "reference_faces", scope.People.ReferenceFaces)
	add("people", "average_reference_faces_per_person", fmt.Sprintf("%.3f", scope.People.AverageReferenceFacesPerPerson))
	add("people", "maximum_reference_faces_per_person", scope.People.MaximumReferenceFacesPerPerson)
	add("people", "people_in_multiple_clusters", scope.People.PeopleInMultipleClusters)
	add("recognition", "faces_with_candidates", scope.Recognition.FacesWithCandidates)
	add("recognition", "faces_without_candidates", scope.Recognition.FacesWithoutCandidates)
	add("recognition", "candidate_unresolved_faces", scope.Recognition.CandidateUnresolvedFaces)
	add("recognition", "candidate_coverage_percentage", fmt.Sprintf("%.2f", scope.Recognition.CandidateCoveragePercentage))
	add("recognition", "average_top_similarity", fmt.Sprintf("%.4f", scope.Recognition.AverageTopSimilarity))
	add("recognition", "average_top_margin", fmt.Sprintf("%.4f", scope.Recognition.AverageTopMargin))
	add("recognition", "reference_recommendations", scope.Recognition.ReferenceRecommendations)
	add("recognition", "possible_candidate_targets", scope.Recognition.PossibleCandidateTargets)
	add("clustering", "active_clusters", scope.Clustering.ActiveClusters)
	add("clustering", "singleton_clusters", scope.Clustering.SingletonClusters)
	add("clustering", "multi_face_clusters", scope.Clustering.MultiFaceClusters)
	add("clustering", "mixed_clusters", scope.Clustering.MixedClusters)
	add("clustering", "faces_in_mixed_clusters", scope.Clustering.FacesInMixedClusters)
	add("clustering", "faces_in_review_clusters", scope.Clustering.FacesInReviewClusters)
	add("clustering", "faces_without_current_assignment", scope.Clustering.FacesWithoutCurrentAssignment)
	add("clustering", "largest_cluster", scope.Clustering.LargestCluster)
	add("clustering", "average_cluster_size", fmt.Sprintf("%.3f", scope.Clustering.AverageClusterSize))
	add("clustering", "average_purity", fmt.Sprintf("%.4f", scope.Clustering.AveragePurity))
	add("clustering", "average_consistency", fmt.Sprintf("%.4f", scope.Clustering.AverageConsistency))
	add("clustering", "average_connectivity", fmt.Sprintf("%.4f", scope.Clustering.AverageConnectivity))
	return rows
}
