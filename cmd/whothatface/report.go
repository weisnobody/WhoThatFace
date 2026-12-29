package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/weisnobody/whothatface/internal/app"
	"github.com/weisnobody/whothatface/internal/report"
)

func reportCommand(ctx context.Context, application *app.App, args []string, jsonOutput bool, stdout, stderr io.Writer) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		return helpCommand(stdout, jsonOutput, []string{"report"})
	}
	if len(args) >= 2 && args[0] == "summary" && (args[1] == "-h" || args[1] == "--help") {
		return helpCommand(stdout, jsonOutput, []string{"report"})
	}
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

type reportRow struct{ Section, Metric, Value, Percentage string }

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
		fmt.Fprintf(stdout, "Pipeline: %s %s (%s)\n", result.ActivePipeline.ModelFamily, result.ActivePipeline.ModelVersion, shortReportID(result.ActivePipeline.ID))
	}
	if result.ActiveClustering != nil {
		fmt.Fprintf(stdout, "Clustering: %s %s (%s)\n", result.ActiveClustering.Algorithm, result.ActiveClustering.AlgorithmVersion, shortReportID(result.ActiveClustering.ID))
	}
	for _, collection := range result.Collections {
		fmt.Fprintf(stdout, "\nCOLLECTION: %s\n", collection.Collection.Name)
		writeTextScope(stdout, collection.Scope)
	}
	if result.Totals != nil {
		fmt.Fprintln(stdout, "\nTOTALS")
		writeTextScope(stdout, *result.Totals)
		writeTextCrossCollection(stdout, result.CrossCollection)
	}
	writeTextOperational(stdout, result.Operational)
	return nil
}

func writeTextScope(stdout io.Writer, scope report.ScopeReport) {
	sections := []struct {
		name string
		rows []reportRow
	}{
		{"Photos", reportScopeRows(scope, "photos")}, {"Faces", reportScopeRows(scope, "faces")},
		{"People", reportScopeRows(scope, "people")}, {"Recognition", reportScopeRows(scope, "recognition")},
		{"Clustering", reportScopeRows(scope, "clustering")},
	}
	for i, section := range sections {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintln(stdout, section.name)
		writeFixedRows(stdout, section.rows)
	}
}

func writeFixedRows(stdout io.Writer, rows []reportRow) {
	if len(rows) == 0 {
		fmt.Fprintln(stdout, "  (none)")
		return
	}
	width := 7
	for _, row := range rows {
		if len(row.Metric) > width {
			width = len(row.Metric)
		}
	}
	fmt.Fprintf(stdout, "  %-*s  %12s  %10s\n", width, "Metric", "Value", "Percentage")
	for _, row := range rows {
		fmt.Fprintf(stdout, "  %-*s  %12s  %10s\n", width, row.Metric, row.Value, row.Percentage)
	}
}

func writeTextCrossCollection(stdout io.Writer, cross report.CrossCollection) {
	fmt.Fprintln(stdout, "\nCROSS-COLLECTION CLUSTERS")
	rows := []reportRow{{Metric: "cross_collection_clusters", Value: fmt.Sprint(cross.CrossCollectionClusters)}, {Metric: "faces_in_cross_collection_clusters", Value: fmt.Sprint(cross.FacesInCrossCollectionClusters)}}
	for _, key := range sortedStringMapKeys(cross.ClustersByCollectionCount) {
		rows = append(rows, reportRow{Metric: "clusters_by_collection_count " + key, Value: fmt.Sprint(cross.ClustersByCollectionCount[key])})
	}
	for _, key := range sortedStringMapKeys(cross.CombinationCounts) {
		rows = append(rows, reportRow{Metric: "collection_combination " + key, Value: fmt.Sprint(cross.CombinationCounts[key])})
	}
	writeFixedRows(stdout, rows)
}

func writeTextOperational(stdout io.Writer, operational report.Operational) {
	fmt.Fprintln(stdout, "\nOPERATIONAL HEALTH")
	rows := []reportRow{}
	add := func(prefix string, values map[string]int) {
		for _, key := range sortedStringMapKeys(values) {
			rows = append(rows, reportRow{Metric: prefix + " " + key, Value: fmt.Sprint(values[key])})
		}
	}
	add("job", operational.JobsByStatus)
	add("job_item", operational.JobItemsByStatus)
	add("scan_run", operational.ScanRunsByStatus)
	add("analysis", operational.AnalysesByStatus)
	add("job_error", operational.JobErrorCounts)
	writeFixedRows(stdout, rows)
}

func writeMarkdownReport(stdout io.Writer, result report.Report) error {
	fmt.Fprintf(stdout, "# Summary Report\n\nGenerated: `%s`\n\n", result.GeneratedAt)
	if result.ActivePipeline != nil {
		fmt.Fprintf(stdout, "Pipeline: `%s %s (%s)`\n\n", result.ActivePipeline.ModelFamily, result.ActivePipeline.ModelVersion, shortReportID(result.ActivePipeline.ID))
	}
	if result.ActiveClustering != nil {
		fmt.Fprintf(stdout, "Clustering: `%s %s (%s)`\n\n", result.ActiveClustering.Algorithm, result.ActiveClustering.AlgorithmVersion, shortReportID(result.ActiveClustering.ID))
	}
	for _, collection := range result.Collections {
		fmt.Fprintf(stdout, "## %s\n\n", collection.Collection.Name)
		writeMarkdownScope(stdout, collection.Scope)
	}
	if result.Totals != nil {
		fmt.Fprintln(stdout, "## Totals")
		writeMarkdownScope(stdout, *result.Totals)
		writeMarkdownCrossCollection(stdout, result.CrossCollection)
	}
	writeMarkdownOperational(stdout, result.Operational)
	return nil
}

func writeMarkdownScope(stdout io.Writer, scope report.ScopeReport) {
	sections := []struct {
		name string
		rows []reportRow
	}{
		{"Photos", reportScopeRows(scope, "photos")}, {"Faces", reportScopeRows(scope, "faces")},
		{"People", reportScopeRows(scope, "people")}, {"Recognition", reportScopeRows(scope, "recognition")},
		{"Clustering", reportScopeRows(scope, "clustering")},
	}
	for _, section := range sections {
		fmt.Fprintf(stdout, "### %s\n\n| Metric | Value | Percentage |\n|---|---:|---:|\n", section.name)
		for _, row := range section.rows {
			fmt.Fprintf(stdout, "| %s | %s | %s |\n", markdownCell(row.Metric), markdownCell(row.Value), markdownCell(row.Percentage))
		}
		fmt.Fprintln(stdout)
	}
}

func writeMarkdownCrossCollection(stdout io.Writer, cross report.CrossCollection) {
	fmt.Fprintln(stdout, "### Cross-collection clusters\n\n| Metric | Value | Percentage |\n|---|---:|---:|")
	rows := []reportRow{{Metric: "cross_collection_clusters", Value: fmt.Sprint(cross.CrossCollectionClusters)}, {Metric: "faces_in_cross_collection_clusters", Value: fmt.Sprint(cross.FacesInCrossCollectionClusters)}}
	for _, key := range sortedStringMapKeys(cross.ClustersByCollectionCount) {
		rows = append(rows, reportRow{Metric: "clusters_by_collection_count " + key, Value: fmt.Sprint(cross.ClustersByCollectionCount[key])})
	}
	for _, key := range sortedStringMapKeys(cross.CombinationCounts) {
		rows = append(rows, reportRow{Metric: "collection_combination " + key, Value: fmt.Sprint(cross.CombinationCounts[key])})
	}
	for _, row := range rows {
		fmt.Fprintf(stdout, "| %s | %s | %s |\n", markdownCell(row.Metric), markdownCell(row.Value), markdownCell(row.Percentage))
	}
	fmt.Fprintln(stdout)
}

func writeMarkdownOperational(stdout io.Writer, operational report.Operational) {
	fmt.Fprintln(stdout, "### Operational health\n\n| Metric | Value | Percentage |\n|---|---:|---:|")
	add := func(prefix string, values map[string]int) {
		for _, key := range sortedStringMapKeys(values) {
			fmt.Fprintf(stdout, "| %s | %d |  |\n", markdownCell(prefix+" "+key), values[key])
		}
	}
	add("job", operational.JobsByStatus)
	add("job_item", operational.JobItemsByStatus)
	add("scan_run", operational.ScanRunsByStatus)
	add("analysis", operational.AnalysesByStatus)
	add("job_error", operational.JobErrorCounts)
	fmt.Fprintln(stdout)
}

func writeCSVReport(stdout io.Writer, result report.Report) error {
	w := csv.NewWriter(stdout)
	if err := w.Write([]string{"scope", "collection_id", "section", "metric", "value", "denominator", "percentage", "notes"}); err != nil {
		return err
	}
	for _, collection := range result.Collections {
		writeCSVScope(w, "collection", collection.Collection.ID, collection.Scope)
	}
	if result.Totals != nil {
		writeCSVScope(w, "total", "", *result.Totals)
	}
	w.Flush()
	return w.Error()
}

func writeCSVScope(w *csv.Writer, scopeName, collectionID string, scope report.ScopeReport) {
	for _, row := range allScopeRows(scope) {
		_ = w.Write([]string{scopeName, collectionID, row.Section, row.Metric, row.Value, "", row.Percentage, ""})
	}
}

func reportScopeRows(scope report.ScopeReport, section string) []reportRow {
	rows := []reportRow{}
	add := func(metric, value, percentage string) {
		rows = append(rows, reportRow{Section: section, Metric: metric, Value: value, Percentage: percentage})
	}
	pct := func(value, denominator int) string {
		if denominator == 0 {
			return ""
		}
		return fmt.Sprintf("%.1f%%", float64(value)*100/float64(denominator))
	}
	switch section {
	case "photos":
		add("photo_paths", fmt.Sprint(scope.Photos.PhotoPaths), "")
		add("missing_paths", fmt.Sprint(scope.Photos.MissingPaths), pct(scope.Photos.MissingPaths, scope.Photos.PhotoPaths))
		add("photo_assets", fmt.Sprint(scope.Photos.PhotoAssets), "")
		add("multiple_collections", fmt.Sprint(scope.Photos.MultipleCollections), pct(scope.Photos.MultipleCollections, scope.Photos.PhotoAssets))
		add("analyzed_assets", fmt.Sprint(scope.Photos.AnalyzedAssets), pct(scope.Photos.AnalyzedAssets, scope.Photos.PhotoAssets))
		add("analysis_completed", fmt.Sprint(scope.Photos.AnalysisCompleted), pct(scope.Photos.AnalysisCompleted, scope.Photos.PhotoAssets))
		add("analysis_failed", fmt.Sprint(scope.Photos.AnalysisFailed), pct(scope.Photos.AnalysisFailed, scope.Photos.PhotoAssets))
		add("analysis_completed_with_errors", fmt.Sprint(scope.Photos.AnalysisCompletedWithErrors), pct(scope.Photos.AnalysisCompletedWithErrors, scope.Photos.PhotoAssets))
		add("photos_with_faces", fmt.Sprint(scope.Photos.PhotosWithFaces), pct(scope.Photos.PhotosWithFaces, scope.Photos.PhotoAssets))
		add("photos_without_faces", fmt.Sprint(scope.Photos.PhotosWithoutFaces), pct(scope.Photos.PhotosWithoutFaces, scope.Photos.PhotoAssets))
		add("faces", fmt.Sprint(scope.Photos.Faces), "")
		add("average_faces_per_photo", fmt.Sprintf("%.2f", scope.Photos.AverageFacesPerPhoto), "")
	case "faces":
		for _, key := range sortedStringMapKeys(scope.Faces.AssignmentStates) {
			add("assignment_"+key, fmt.Sprint(scope.Faces.AssignmentStates[key]), pct(scope.Faces.AssignmentStates[key], scope.Photos.Faces))
		}
		add("assigned_faces", fmt.Sprint(scope.Faces.AssignedFaces), pct(scope.Faces.AssignedFaces, scope.Photos.Faces))
		add("unassigned_faces", fmt.Sprint(scope.Faces.UnassignedFaces), pct(scope.Faces.UnassignedFaces, scope.Photos.Faces))
		for _, key := range sortedStringMapKeys(scope.Faces.Dispositions) {
			add("disposition_"+key, fmt.Sprint(scope.Faces.Dispositions[key]), pct(scope.Faces.Dispositions[key], scope.Photos.Faces))
		}
	case "people":
		denom := scope.People.PeopleWithFaces
		add("people_records", fmt.Sprint(scope.People.PeopleRecords), "")
		add("people_with_faces", fmt.Sprint(scope.People.PeopleWithFaces), pct(scope.People.PeopleWithFaces, scope.People.PeopleRecords))
		add("people_without_faces", fmt.Sprint(scope.People.PeopleWithoutFaces), pct(scope.People.PeopleWithoutFaces, scope.People.PeopleRecords))
		for _, item := range []struct {
			name  string
			value int
		}{{"named_people", scope.People.NamedPeople}, {"unnamed_people", scope.People.UnnamedPeople}, {"provisional_people", scope.People.ProvisionalPeople}, {"provisional_people_with_faces", scope.People.ProvisionalPeopleWithFaces}, {"provisional_people_without_faces", scope.People.ProvisionalPeopleWithoutFaces}, {"people_with_user_faces", scope.People.PeopleWithUserFaces}, {"people_with_system_faces", scope.People.PeopleWithSystemFaces}, {"people_with_provisional_faces", scope.People.PeopleWithProvisionalFaces}, {"people_with_references", scope.People.PeopleWithReferences}, {"people_in_one_cluster", scope.People.PeopleInOneCluster}, {"people_in_multiple_clusters", scope.People.PeopleInMultipleClusters}} {
			add(item.name, fmt.Sprint(item.value), pct(item.value, denom))
		}
		add("reference_faces", fmt.Sprint(scope.People.ReferenceFaces), pct(scope.People.ReferenceFaces, scope.Photos.Faces))
		add("average_reference_faces_per_person", fmt.Sprintf("%.2f", scope.People.AverageReferenceFacesPerPerson), "")
		add("maximum_reference_faces_per_person", fmt.Sprint(scope.People.MaximumReferenceFacesPerPerson), "")
		for _, bucket := range scope.People.PeopleClusterHistogram {
			add("people_in_"+bucket.Label+"_clusters", fmt.Sprintf("%d people; %d faces", bucket.Count, bucket.Faces), fmt.Sprintf("%.1f%%", bucket.Percentage))
		}
	case "recognition":
		for _, item := range []struct {
			name         string
			value, denom int
		}{{"faces_with_candidates", scope.Recognition.FacesWithCandidates, scope.Photos.Faces}, {"faces_without_candidates", scope.Recognition.FacesWithoutCandidates, scope.Photos.Faces}, {"candidate_unresolved_faces", scope.Recognition.CandidateUnresolvedFaces, scope.Photos.Faces}, {"reference_recommendations", scope.Recognition.ReferenceRecommendations, scope.People.PeopleWithFaces}, {"recommendation_people", scope.Recognition.RecommendationPeople, scope.People.PeopleWithFaces}, {"possible_candidate_targets", scope.Recognition.PossibleCandidateTargets, scope.Photos.Faces}, {"possible_candidate_rows", scope.Recognition.PossibleCandidateRows, 0}} {
			add(item.name, fmt.Sprint(item.value), pct(item.value, item.denom))
		}
		add("candidate_coverage", fmt.Sprintf("%.1f%%", scope.Recognition.CandidateCoveragePercentage), "")
		add("average_top_similarity", fmt.Sprintf("%.3f", scope.Recognition.AverageTopSimilarity), "")
		add("average_top_margin", fmt.Sprintf("%.3f", scope.Recognition.AverageTopMargin), "")
		for _, availability := range sortedNestedMapKeys(scope.Recognition.AssignmentByCandidateAvailability) {
			for _, state := range sortedStringMapKeys(scope.Recognition.AssignmentByCandidateAvailability[availability]) {
				value := scope.Recognition.AssignmentByCandidateAvailability[availability][state]
				add("assignment_"+availability+"_"+state, fmt.Sprint(value), pct(value, scope.Photos.Faces))
			}
		}
	case "clustering":
		for _, item := range []struct {
			name         string
			value, denom int
		}{{"active_clusters", scope.Clustering.ActiveClusters, 0}, {"singleton_clusters", scope.Clustering.SingletonClusters, scope.Clustering.ActiveClusters}, {"multi_face_clusters", scope.Clustering.MultiFaceClusters, scope.Clustering.ActiveClusters}, {"mixed_clusters", scope.Clustering.MixedClusters, scope.Clustering.ActiveClusters}, {"faces_in_mixed_clusters", scope.Clustering.FacesInMixedClusters, scope.Photos.Faces}, {"faces_in_review_clusters", scope.Clustering.FacesInReviewClusters, scope.Photos.Faces}, {"faces_without_current_assignment", scope.Clustering.FacesWithoutCurrentAssignment, scope.Photos.Faces}, {"largest_cluster", scope.Clustering.LargestCluster, 0}} {
			add(item.name, fmt.Sprint(item.value), pct(item.value, item.denom))
		}
		for _, item := range []struct{ name, value string }{{"average_cluster_size", fmt.Sprintf("%.2f", scope.Clustering.AverageClusterSize)}, {"median_cluster_size", fmt.Sprintf("%.2f", scope.Clustering.MedianClusterSize)}, {"average_purity", fmt.Sprintf("%.3f", scope.Clustering.AveragePurity)}, {"average_consistency", fmt.Sprintf("%.3f", scope.Clustering.AverageConsistency)}, {"average_connectivity", fmt.Sprintf("%.3f", scope.Clustering.AverageConnectivity)}} {
			add(item.name, item.value, "")
		}
		for _, bucket := range scope.Clustering.PeoplePerMultiFaceCluster {
			add("multi_face_clusters_with_"+bucket.Label+"_people", fmt.Sprint(bucket.Count), fmt.Sprintf("%.1f%%", bucket.Percentage))
		}
		for _, bucket := range scope.Clustering.PeoplePerMixedCluster {
			add("mixed_clusters_with_"+bucket.Label+"_people", fmt.Sprint(bucket.Count), fmt.Sprintf("%.1f%%", bucket.Percentage))
		}
		for _, bucket := range scope.Clustering.FacesPerCluster {
			add("clusters_with_"+bucket.Label+"_faces", fmt.Sprint(bucket.Count), fmt.Sprintf("%.1f%%", bucket.Percentage))
		}
	}
	return rows
}

func allScopeRows(scope report.ScopeReport) []reportRow {
	result := []reportRow{}
	for _, section := range []string{"photos", "faces", "people", "recognition", "clustering"} {
		result = append(result, reportScopeRows(scope, section)...)
	}
	return result
}
func shortReportID(value string) string {
	if len(value) <= 8 {
		return value
	}
	return value[len(value)-8:]
}
func markdownCell(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "|", "\\|"), "\n", " ")
}
func sortedStringMapKeys(values map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedNestedMapKeys(values map[string]map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
