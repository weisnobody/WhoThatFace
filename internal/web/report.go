package web

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strings"

	"github.com/weisnobody/whothatface/internal/report"
)

func (s *Server) reportSummary(w http.ResponseWriter, r *http.Request) {
	account, ok := s.requireAccount(w, r)
	if !ok {
		return
	}
	allowed, err := s.auth.AccessibleCollections(r.Context(), account.ID)
	if err != nil {
		http.Error(w, "permission lookup failed", http.StatusInternalServerError)
		return
	}
	selected := r.URL.Query()["collection_id"]
	if len(selected) == 0 {
		selected = append(selected, allowed...)
	}
	if allowed != nil && len(selected) == 0 {
		http.Error(w, "account has no accessible collections", http.StatusForbidden)
		return
	}
	if allowed != nil {
		allowedSet := map[string]bool{}
		for _, id := range allowed {
			allowedSet[id] = true
		}
		for _, id := range selected {
			if !allowedSet[id] {
				http.Error(w, "collection is not accessible", http.StatusForbidden)
				return
			}
		}
	}
	showCollections := r.URL.Query().Get("show_collections") == "true"
	result, err := report.Build(r.Context(), s.db, report.Options{CollectionIDs: selected, IncludeTotals: true, IncludeSections: showCollections})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body := renderReportSummary(result, selected, showCollections, allowed)
	s.render(w, map[string]any{
		"Title":      "Summary report",
		"Account":    account,
		"Breadcrumb": template.HTML(`<a href="/">Dashboard</a>`),
		"Body":       template.HTML(body),
		"PageStyle":  template.CSS(`#report-controls{display:flex;align-items:end;gap:.75rem;flex-wrap:wrap;margin:1rem 0}.report-card{display:inline-block;vertical-align:top;min-width:15rem;margin:.35rem;padding:.75rem;border:1px solid #ccc;border-radius:6px}.report-card h3{margin-top:0}.report-table{margin:1rem 0}.report-table td,.report-table th{white-space:nowrap}.report-section{margin:1.5rem 0}.report-muted{color:#666;font-size:.9em}.report-histogram{margin:1rem 0}.report-histogram h4{margin-bottom:.25rem}.report-bar{height:1em;background:#4b78a8;min-width:2px}`),
	})
}

func renderReportSummary(result report.Report, selected []string, showCollections bool, allowed []string) string {
	var body strings.Builder
	body.WriteString(`<h1>Summary report</h1><p class="report-muted">Generated ` + template.HTMLEscapeString(result.GeneratedAt) + ` · ` + fmt.Sprint(len(result.SelectedCollections)) + ` collection(s)</p>`)
	if result.ActivePipeline != nil {
		body.WriteString(`<p class="report-muted">Pipeline: ` + template.HTMLEscapeString(result.ActivePipeline.ModelFamily+" "+result.ActivePipeline.ModelVersion) + ` (` + template.HTMLEscapeString(reportShortID(result.ActivePipeline.ID)) + `)</p>`)
	}
	if result.ActiveClustering != nil {
		body.WriteString(`<p class="report-muted">Clustering: ` + template.HTMLEscapeString(result.ActiveClustering.Algorithm+" "+result.ActiveClustering.AlgorithmVersion) + ` (` + template.HTMLEscapeString(reportShortID(result.ActiveClustering.ID)) + `)</p>`)
	}
	body.WriteString(`<form id="report-controls" method="get" action="/report/summary"><label>Collections<br><select name="collection_id" multiple size="` + fmt.Sprint(maxInt(2, len(result.SelectedCollections))) + `">`)
	for _, collection := range result.SelectedCollections {
		selectedAttr := ""
		for _, id := range selected {
			if id == collection.ID {
				selectedAttr = " selected"
				break
			}
		}
		body.WriteString(`<option value="` + template.HTMLEscapeString(collection.ID) + `"` + selectedAttr + `>` + template.HTMLEscapeString(collection.Name) + `</option>`)
	}
	body.WriteString(`</select></label><label><input type="checkbox" name="show_collections" value="true"`)
	if showCollections {
		body.WriteString(` checked`)
	}
	body.WriteString(`> Show collection sections</label><button>Apply</button></form>`)
	if showCollections && len(result.Collections) > 0 {
		body.WriteString(`<section class="report-section"><h2>Collections</h2>`)
		for _, collection := range result.Collections {
			body.WriteString(`<details class="report-section"><summary><strong>` + template.HTMLEscapeString(collection.Collection.Name) + `</strong></summary>`)
			body.WriteString(renderScopeHTML(collection.Scope))
			body.WriteString(`</details>`)
		}
		body.WriteString(`</section>`)
	}
	if result.Totals != nil {
		body.WriteString(`<section class="report-section"><h2>Totals</h2>`)
		body.WriteString(renderScopeHTML(*result.Totals))
		body.WriteString(`</section>`)
	}
	if result.Totals != nil {
		body.WriteString(`<section class="report-section"><h2>Cross-collection clusters</h2><table class="report-table"><tr><th>Metric</th><th>Value</th></tr>`)
		body.WriteString(reportHTMLRow("Cross-collection clusters", result.CrossCollection.CrossCollectionClusters))
		body.WriteString(reportHTMLRow("Faces in cross-collection clusters", result.CrossCollection.FacesInCrossCollectionClusters))
		for _, key := range sortedKeys(result.CrossCollection.ClustersByCollectionCount) {
			body.WriteString(reportHTMLRow("Clusters by collection count "+key, result.CrossCollection.ClustersByCollectionCount[key]))
		}
		for _, key := range sortedKeys(result.CrossCollection.CombinationCounts) {
			body.WriteString(reportHTMLRow("Collection combination "+key, result.CrossCollection.CombinationCounts[key]))
		}
		body.WriteString(`</table></section>`)
	}
	body.WriteString(`<section class="report-section"><h2>Operational health</h2><table class="report-table"><tr><th>Status group</th><th>Counts</th></tr>`)
	body.WriteString(reportHTMLRow("Jobs", result.Operational.JobsByStatus))
	body.WriteString(reportHTMLRow("Job items", result.Operational.JobItemsByStatus))
	body.WriteString(reportHTMLRow("Scan runs", result.Operational.ScanRunsByStatus))
	body.WriteString(reportHTMLRow("Analyses", result.Operational.AnalysesByStatus))
	body.WriteString(reportHTMLRow("Job errors", result.Operational.JobErrorCounts))
	body.WriteString(`</table></section>`)
	_ = allowed
	return body.String()
}

func renderScopeHTML(scope report.ScopeReport) string {
	var body strings.Builder
	pct := func(value, denominator int) string {
		if denominator == 0 {
			return ""
		}
		return fmt.Sprintf("%.1f%%", float64(value)*100/float64(denominator))
	}
	body.WriteString(`<div class="report-card"><h3>Collection coverage</h3><table class="report-table">`)
	body.WriteString(reportHTMLRow("Photo paths", scope.Photos.PhotoPaths))
	body.WriteString(reportHTMLRow("Missing paths", scope.Photos.MissingPaths))
	body.WriteString(reportHTMLRow("Distinct photo assets", scope.Photos.PhotoAssets))
	body.WriteString(reportHTMLRow("Multiple collections", fmt.Sprintf("%d (%s)", scope.Photos.MultipleCollections, pct(scope.Photos.MultipleCollections, scope.Photos.PhotoAssets))))
	body.WriteString(reportHTMLRow("Analyzed assets", scope.Photos.AnalyzedAssets))
	body.WriteString(reportHTMLRow("Photos with faces", fmt.Sprintf("%d (%s)", scope.Photos.PhotosWithFaces, pct(scope.Photos.PhotosWithFaces, scope.Photos.PhotoAssets))))
	body.WriteString(reportHTMLRow("Photos without faces", fmt.Sprintf("%d (%s)", scope.Photos.PhotosWithoutFaces, pct(scope.Photos.PhotosWithoutFaces, scope.Photos.PhotoAssets))))
	body.WriteString(reportHTMLRow("Faces", scope.Photos.Faces))
	body.WriteString(reportHTMLRow("Face-photo percentage", fmt.Sprintf("%.1f%%", scope.Photos.FacePhotoPercentage)))
	body.WriteString(`</table></div>`)
	body.WriteString(`<div class="report-card"><h3>Assignments</h3><table class="report-table">`)
	for _, key := range sortedKeys(scope.Faces.AssignmentStates) {
		body.WriteString(reportHTMLRow(key, fmt.Sprintf("%d (%s)", scope.Faces.AssignmentStates[key], pct(scope.Faces.AssignmentStates[key], scope.Photos.Faces))))
	}
	body.WriteString(reportHTMLRow("Assigned faces", fmt.Sprintf("%d (%s)", scope.Faces.AssignedFaces, pct(scope.Faces.AssignedFaces, scope.Photos.Faces))))
	body.WriteString(reportHTMLRow("Unassigned faces", fmt.Sprintf("%d (%s)", scope.Faces.UnassignedFaces, pct(scope.Faces.UnassignedFaces, scope.Photos.Faces))))
	for _, key := range sortedKeys(scope.Faces.Dispositions) {
		body.WriteString(reportHTMLRow("Disposition: "+key, scope.Faces.Dispositions[key]))
	}
	body.WriteString(`</table></div>`)
	body.WriteString(`<div class="report-card"><h3>People and references</h3><table class="report-table">`)
	body.WriteString(reportHTMLRow("People records", scope.People.PeopleRecords))
	body.WriteString(reportHTMLRow("People with faces", fmt.Sprintf("%d (%s)", scope.People.PeopleWithFaces, pct(scope.People.PeopleWithFaces, scope.People.PeopleRecords))))
	body.WriteString(reportHTMLRow("People without faces", fmt.Sprintf("%d (%s)", scope.People.PeopleWithoutFaces, pct(scope.People.PeopleWithoutFaces, scope.People.PeopleRecords))))
	body.WriteString(reportHTMLRow("Named people", fmt.Sprintf("%d (%s)", scope.People.NamedPeople, pct(scope.People.NamedPeople, scope.People.PeopleWithFaces))))
	body.WriteString(reportHTMLRow("Unnamed people", fmt.Sprintf("%d (%s)", scope.People.UnnamedPeople, pct(scope.People.UnnamedPeople, scope.People.PeopleWithFaces))))
	body.WriteString(reportHTMLRow("Provisional people", fmt.Sprintf("%d (%s)", scope.People.ProvisionalPeople, pct(scope.People.ProvisionalPeople, scope.People.PeopleWithFaces))))
	body.WriteString(reportHTMLRow("Provisional people without faces", scope.People.ProvisionalPeopleWithoutFaces))
	body.WriteString(reportHTMLRow("People with references", scope.People.PeopleWithReferences))
	body.WriteString(reportHTMLRow("Reference faces", scope.People.ReferenceFaces))
	body.WriteString(reportHTMLRow("Average reference faces/person", fmt.Sprintf("%.2f", scope.People.AverageReferenceFacesPerPerson)))
	body.WriteString(reportHTMLRow("Maximum reference faces/person", scope.People.MaximumReferenceFacesPerPerson))
	body.WriteString(reportHTMLRow("People in multiple clusters", scope.People.PeopleInMultipleClusters))
	body.WriteString(`</table>`)
	body.WriteString(renderHistogram("People represented in multiple clusters", scope.People.PeopleClusterHistogram, true))
	body.WriteString(`</div>`)
	body.WriteString(`<div class="report-card"><h3>Recognition</h3><table class="report-table">`)
	body.WriteString(reportHTMLRow("Faces with candidates", scope.Recognition.FacesWithCandidates))
	body.WriteString(reportHTMLRow("Faces without candidates", scope.Recognition.FacesWithoutCandidates))
	body.WriteString(reportHTMLRow("Candidate unresolved faces", scope.Recognition.CandidateUnresolvedFaces))
	body.WriteString(reportHTMLRow("Candidate coverage", fmt.Sprintf("%.1f%%", scope.Recognition.CandidateCoveragePercentage)))
	body.WriteString(reportHTMLRow("Average top similarity", fmt.Sprintf("%.3f", scope.Recognition.AverageTopSimilarity)))
	body.WriteString(reportHTMLRow("Average top margin", fmt.Sprintf("%.3f", scope.Recognition.AverageTopMargin)))
	body.WriteString(reportHTMLRow("Reference recommendations", scope.Recognition.ReferenceRecommendations))
	body.WriteString(reportHTMLRow("Possible candidate targets", scope.Recognition.PossibleCandidateTargets))
	body.WriteString(`</table></div>`)
	body.WriteString(`<div class="report-card"><h3>Clustering</h3><table class="report-table">`)
	body.WriteString(reportHTMLRow("Active clusters", scope.Clustering.ActiveClusters))
	body.WriteString(reportHTMLRow("Singleton clusters", scope.Clustering.SingletonClusters))
	body.WriteString(reportHTMLRow("Multi-face clusters", scope.Clustering.MultiFaceClusters))
	body.WriteString(reportHTMLRow("Mixed clusters", scope.Clustering.MixedClusters))
	body.WriteString(reportHTMLRow("Faces in mixed clusters", scope.Clustering.FacesInMixedClusters))
	body.WriteString(reportHTMLRow("Faces in review clusters", scope.Clustering.FacesInReviewClusters))
	body.WriteString(reportHTMLRow("Cluster faces without assignment", scope.Clustering.FacesWithoutCurrentAssignment))
	body.WriteString(reportHTMLRow("Largest cluster", scope.Clustering.LargestCluster))
	body.WriteString(reportHTMLRow("Average cluster size", fmt.Sprintf("%.2f", scope.Clustering.AverageClusterSize)))
	body.WriteString(reportHTMLRow("Average purity", fmt.Sprintf("%.3f", scope.Clustering.AveragePurity)))
	body.WriteString(reportHTMLRow("Average consistency", fmt.Sprintf("%.3f", scope.Clustering.AverageConsistency)))
	body.WriteString(reportHTMLRow("Average connectivity", fmt.Sprintf("%.3f", scope.Clustering.AverageConnectivity)))
	body.WriteString(`</table>`)
	body.WriteString(renderHistogram("Multi-face clusters by people", scope.Clustering.PeoplePerMultiFaceCluster, false))
	body.WriteString(renderHistogram("Mixed clusters by people", scope.Clustering.PeoplePerMixedCluster, false))
	body.WriteString(renderHistogram("Clusters by face count", scope.Clustering.FacesPerCluster, false))
	body.WriteString(`</div>`)
	return body.String()
}

func reportHTMLRow(label string, value any) string {
	return `<tr><th>` + template.HTMLEscapeString(label) + `</th><td>` + template.HTMLEscapeString(fmt.Sprint(value)) + `</td></tr>`
}

func sortedKeys(values map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func renderHistogram(title string, buckets []report.HistogramBucket, includeFaces bool) string {
	if len(buckets) == 0 {
		return ""
	}
	max := 0
	for _, bucket := range buckets {
		if bucket.Count > max {
			max = bucket.Count
		}
	}
	var body strings.Builder
	body.WriteString(`<div class="report-histogram"><h4>` + template.HTMLEscapeString(title) + `</h4><table class="report-table"><tr><th>Bucket</th><th>Count</th>`)
	if includeFaces {
		body.WriteString(`<th>Faces</th>`)
	}
	body.WriteString(`<th>Percent</th><th>Chart</th></tr>`)
	for _, bucket := range buckets {
		width := 0
		if max > 0 {
			width = bucket.Count * 100 / max
		}
		body.WriteString(`<tr><th>` + template.HTMLEscapeString(bucket.Label) + `</th><td>` + fmt.Sprint(bucket.Count) + `</td>`)
		if includeFaces {
			body.WriteString(`<td>` + fmt.Sprint(bucket.Faces) + `</td>`)
		}
		body.WriteString(`<td>` + fmt.Sprintf("%.1f%%", bucket.Percentage) + `</td><td><div class="report-bar" style="width:` + fmt.Sprint(width) + `%"></div></td></tr>`)
	}
	body.WriteString(`</table></div>`)
	return body.String()
}

func reportShortID(value string) string {
	if len(value) <= 8 {
		return value
	}
	return value[len(value)-8:]
}
