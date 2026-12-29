// Package report builds read-only collection and identity summary reports.
package report

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"
)

const SchemaVersion = "1"

type Collection struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Options struct {
	CollectionIDs   []string
	IncludeTotals   bool
	IncludeSections bool
}

type Report struct {
	SchemaVersion       string             `json:"schema_version"`
	GeneratedAt         string             `json:"generated_at"`
	SelectedCollections []Collection       `json:"selected_collections"`
	Totals              *ScopeReport       `json:"totals,omitempty"`
	Collections         []CollectionReport `json:"collections,omitempty"`
	ActiveClustering    *ClusteringRun     `json:"active_clustering,omitempty"`
	ActivePipeline      *PipelineMetadata  `json:"active_pipeline,omitempty"`
	CrossCollection     CrossCollection    `json:"cross_collection"`
	Operational         Operational        `json:"operational"`
}

type PipelineMetadata struct {
	ID                 string `json:"id"`
	ModelFamily        string `json:"model_family"`
	ModelVersion       string `json:"model_version"`
	ExecutionProvider  string `json:"execution_provider"`
	EmbeddingDimension int    `json:"embedding_dimension"`
}

type CollectionReport struct {
	Collection Collection  `json:"collection"`
	Scope      ScopeReport `json:"scope"`
}

type ScopeReport struct {
	Photos      PhotoMetrics       `json:"photos"`
	Faces       FaceMetrics        `json:"faces"`
	People      PeopleMetrics      `json:"people"`
	Recognition RecognitionMetrics `json:"recognition"`
	Clustering  ClusteringMetrics  `json:"clustering"`
}

type PhotoMetrics struct {
	PhotoPaths                  int     `json:"photo_paths"`
	MissingPaths                int     `json:"missing_paths"`
	PhotoAssets                 int     `json:"photo_assets"`
	AnalyzedAssets              int     `json:"analyzed_assets"`
	AnalysisCompleted           int     `json:"analysis_completed"`
	AnalysisFailed              int     `json:"analysis_failed"`
	AnalysisCompletedWithErrors int     `json:"analysis_completed_with_errors"`
	PhotosWithFaces             int     `json:"photos_with_faces"`
	PhotosWithoutFaces          int     `json:"photos_without_faces"`
	Faces                       int     `json:"faces"`
	AverageFacesPerPhoto        float64 `json:"average_faces_per_photo_with_faces"`
	FacePhotoPercentage         float64 `json:"face_photo_percentage"`
	MultipleCollections         int     `json:"multiple_collections"`
}

type FaceMetrics struct {
	AssignmentStates map[string]int `json:"assignment_states"`
	AssignedFaces    int            `json:"assigned_faces"`
	UnassignedFaces  int            `json:"unassigned_faces"`
	Dispositions     map[string]int `json:"dispositions"`
}

type HistogramBucket struct {
	Label      string  `json:"label"`
	Count      int     `json:"count"`
	Faces      int     `json:"faces,omitempty"`
	Percentage float64 `json:"percentage"`
}

type PeopleMetrics struct {
	PeopleRecords                  int               `json:"people_records"`
	PeopleWithFaces                int               `json:"people_with_faces"`
	PeopleWithoutFaces             int               `json:"people_without_faces"`
	NamedPeople                    int               `json:"named_people"`
	UnnamedPeople                  int               `json:"unnamed_people"`
	ProvisionalPeople              int               `json:"provisional_people"`
	ProvisionalPeopleWithFaces     int               `json:"provisional_people_with_faces"`
	ProvisionalPeopleWithoutFaces  int               `json:"provisional_people_without_faces"`
	PeopleWithUserFaces            int               `json:"people_with_user_faces"`
	PeopleWithSystemFaces          int               `json:"people_with_system_faces"`
	PeopleWithProvisionalFaces     int               `json:"people_with_provisional_faces"`
	PeopleWithReferences           int               `json:"people_with_references"`
	ReferenceFaces                 int               `json:"reference_faces"`
	AverageReferenceFacesPerPerson float64           `json:"average_reference_faces_per_person"`
	MaximumReferenceFacesPerPerson int               `json:"maximum_reference_faces_per_person"`
	PeopleInMultipleClusters       int               `json:"people_in_multiple_clusters"`
	PeopleInOneCluster             int               `json:"people_in_one_cluster"`
	PeopleClusterHistogram         []HistogramBucket `json:"people_cluster_histogram,omitempty"`
}

type RecognitionMetrics struct {
	FacesWithCandidates               int                       `json:"faces_with_candidates"`
	FacesWithoutCandidates            int                       `json:"faces_without_candidates"`
	CandidateUnresolvedFaces          int                       `json:"candidate_unresolved_faces"`
	CandidateCoveragePercentage       float64                   `json:"candidate_coverage_percentage"`
	AverageTopSimilarity              float64                   `json:"average_top_similarity"`
	AverageTopMargin                  float64                   `json:"average_top_margin"`
	ReferenceRecommendations          int                       `json:"reference_recommendations"`
	RecommendationPeople              int                       `json:"recommendation_people"`
	PossibleCandidateTargets          int                       `json:"possible_candidate_targets"`
	PossibleCandidateRows             int                       `json:"possible_candidate_rows"`
	AssignmentByCandidateAvailability map[string]map[string]int `json:"assignment_by_candidate_availability"`
}

type ClusteringRun struct {
	ID                  string  `json:"id"`
	Algorithm           string  `json:"algorithm"`
	AlgorithmVersion    string  `json:"algorithm_version"`
	K                   int     `json:"k"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	Status              string  `json:"status"`
}

type ClusteringMetrics struct {
	ActiveClusters                int               `json:"active_clusters"`
	SingletonClusters             int               `json:"singleton_clusters"`
	MultiFaceClusters             int               `json:"multi_face_clusters"`
	MixedClusters                 int               `json:"mixed_clusters"`
	FacesInMixedClusters          int               `json:"faces_in_mixed_clusters"`
	FacesInReviewClusters         int               `json:"faces_in_review_clusters"`
	FacesWithoutCurrentAssignment int               `json:"faces_without_current_assignment"`
	LargestCluster                int               `json:"largest_cluster"`
	AverageClusterSize            float64           `json:"average_cluster_size"`
	MedianClusterSize             float64           `json:"median_cluster_size"`
	ClusterSizeBuckets            map[string]int    `json:"cluster_size_buckets"`
	AveragePurity                 float64           `json:"average_purity"`
	AverageConsistency            float64           `json:"average_consistency"`
	AverageConnectivity           float64           `json:"average_connectivity"`
	PeopleInMultipleClusters      int               `json:"people_in_multiple_clusters"`
	PeopleInOneCluster            int               `json:"people_in_one_cluster"`
	PeoplePerMultiFaceCluster     []HistogramBucket `json:"people_per_multi_face_cluster_histogram,omitempty"`
	PeoplePerMixedCluster         []HistogramBucket `json:"people_per_mixed_cluster_histogram,omitempty"`
	FacesPerCluster               []HistogramBucket `json:"faces_per_cluster_histogram,omitempty"`
}

type CrossCollection struct {
	ClustersByCollectionCount      map[string]int `json:"clusters_by_collection_count"`
	CombinationCounts              map[string]int `json:"combination_counts"`
	CrossCollectionClusters        int            `json:"cross_collection_clusters"`
	FacesInCrossCollectionClusters int            `json:"faces_in_cross_collection_clusters"`
}

type Operational struct {
	JobsByStatus     map[string]int `json:"jobs_by_status"`
	JobItemsByStatus map[string]int `json:"job_items_by_status"`
	ScanRunsByStatus map[string]int `json:"scan_runs_by_status"`
	AnalysesByStatus map[string]int `json:"analyses_by_status"`
	JobErrorCounts   map[string]int `json:"job_error_counts"`
}

type faceRecord struct {
	ID, AssetID, State, PersonID string
}

type personRecord struct {
	ID, Name    string
	Provisional bool
}

type candidateRecord struct {
	FaceID             string
	Similarity, Margin float64
}

type clusterRecord struct {
	ID                                string
	Mixed                             bool
	ReviewStatus                      string
	Purity, Consistency, Connectivity sql.NullFloat64
	FaceIDs                           []string
}

type scopeData struct {
	CollectionIDs map[string]bool
	AssetIDs      map[string]bool
	FaceIDs       map[string]bool
}

func Build(ctx context.Context, database *sql.DB, options Options) (Report, error) {
	collections, err := loadCollections(ctx, database, options.CollectionIDs)
	if err != nil {
		return Report{}, err
	}
	if len(collections) == 0 {
		return Report{}, fmt.Errorf("no collections selected")
	}
	if !options.IncludeTotals && !options.IncludeSections {
		return Report{}, fmt.Errorf("report must include totals or collection sections")
	}
	if len(collections) == 1 {
		options.IncludeTotals = false
	}

	paths, err := loadPaths(ctx, database, collections)
	if err != nil {
		return Report{}, err
	}
	faces, err := loadFaces(ctx, database, paths)
	if err != nil {
		return Report{}, err
	}
	assignments, err := loadAssignments(ctx, database)
	if err != nil {
		return Report{}, err
	}
	people, err := loadPeople(ctx, database)
	if err != nil {
		return Report{}, err
	}
	references, err := loadReferenceFaces(ctx, database)
	if err != nil {
		return Report{}, err
	}
	dispositions, err := loadDispositions(ctx, database)
	if err != nil {
		return Report{}, err
	}
	candidates, err := loadLatestCandidates(ctx, database)
	if err != nil {
		return Report{}, err
	}
	recommendations, err := loadRecommendations(ctx, database)
	if err != nil {
		return Report{}, err
	}
	possibleTargets, possibleRows, err := loadPossibleCandidates(ctx, database)
	if err != nil {
		return Report{}, err
	}
	activeRun, clusters, err := loadActiveClusters(ctx, database)
	if err != nil {
		return Report{}, err
	}
	activePipeline, err := loadActivePipeline(ctx, database)
	if err != nil {
		return Report{}, err
	}
	operational, err := loadOperational(ctx, database)
	if err != nil {
		return Report{}, err
	}

	allScope := scopeData{CollectionIDs: map[string]bool{}, AssetIDs: map[string]bool{}, FaceIDs: map[string]bool{}}
	for _, collection := range collections {
		allScope.CollectionIDs[collection.ID] = true
	}
	for _, path := range paths {
		if path.Active {
			allScope.AssetIDs[path.AssetID] = true
		}
	}
	for _, face := range faces {
		if allScope.AssetIDs[face.AssetID] {
			allScope.FaceIDs[face.ID] = true
		}
	}

	report := Report{SchemaVersion: SchemaVersion, GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano), SelectedCollections: collections, ActiveClustering: activeRun, ActivePipeline: activePipeline, Operational: operational}
	if options.IncludeTotals {
		totals := buildScopeReport(paths, faces, allScope, assignments, people, references, dispositions, candidates, recommendations, possibleTargets, possibleRows, clusters)
		report.Totals = &totals
		report.CrossCollection = buildCrossCollection(clusters, faces, paths, allScope, collections)
	}
	if options.IncludeSections {
		for _, collection := range collections {
			scope := scopeData{CollectionIDs: map[string]bool{collection.ID: true}, AssetIDs: map[string]bool{}, FaceIDs: map[string]bool{}}
			for _, path := range paths {
				if path.CollectionID == collection.ID && path.Active {
					scope.AssetIDs[path.AssetID] = true
				}
			}
			for _, face := range faces {
				if scope.AssetIDs[face.AssetID] {
					scope.FaceIDs[face.ID] = true
				}
			}
			report.Collections = append(report.Collections, CollectionReport{Collection: collection, Scope: buildScopeReport(paths, faces, scope, assignments, people, references, dispositions, candidates, recommendations, possibleTargets, possibleRows, clusters)})
		}
	}
	return report, nil
}

type pathRecord struct {
	CollectionID, AssetID string
	Active                bool
	AnalysisStatus        string
}

func loadCollections(ctx context.Context, database *sql.DB, ids []string) ([]Collection, error) {
	query := "SELECT id,name FROM collections WHERE enabled=1"
	args := []any{}
	if len(ids) > 0 {
		query += " AND id IN (" + placeholders(len(ids)) + ")"
		for _, id := range ids {
			args = append(args, id)
		}
	}
	query += " ORDER BY name,id"
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Collection{}
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) > 0 && len(result) != len(uniqueStrings(ids)) {
		return nil, fmt.Errorf("one or more requested collections were not found or disabled")
	}
	return result, nil
}

func loadPaths(ctx context.Context, database *sql.DB, collections []Collection) ([]pathRecord, error) {
	ids := make([]string, len(collections))
	for i, c := range collections {
		ids[i] = c.ID
	}
	rows, err := database.QueryContext(ctx, "SELECT collection_id,asset_id,missing_at IS NULL,COALESCE((SELECT status FROM analyses WHERE asset_id=photo_paths.asset_id ORDER BY created_at DESC,id DESC LIMIT 1),'') FROM photo_paths WHERE collection_id IN ("+placeholders(len(ids))+")", stringsToAny(ids)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []pathRecord
	for rows.Next() {
		var p pathRecord
		var active int
		if err := rows.Scan(&p.CollectionID, &p.AssetID, &active, &p.AnalysisStatus); err != nil {
			return nil, err
		}
		p.Active = active == 1
		result = append(result, p)
	}
	return result, rows.Err()
}

func loadFaces(ctx context.Context, database *sql.DB, paths []pathRecord) ([]faceRecord, error) {
	assets := map[string]bool{}
	for _, p := range paths {
		if p.Active {
			assets[p.AssetID] = true
		}
	}
	if len(assets) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(assets))
	for id := range assets {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	rows, err := database.QueryContext(ctx, "SELECT f.id,f.analysis_id,a.asset_id FROM faces f JOIN analyses a ON a.id=f.analysis_id WHERE a.asset_id IN ("+placeholders(len(ids))+")", stringsToAny(ids)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []faceRecord
	for rows.Next() {
		var f faceRecord
		var analysisID string
		if err := rows.Scan(&f.ID, &analysisID, &f.AssetID); err != nil {
			return nil, err
		}
		result = append(result, f)
	}
	return result, rows.Err()
}

func loadAssignments(ctx context.Context, database *sql.DB) (map[string]faceRecord, error) {
	rows, err := database.QueryContext(ctx, "SELECT face_id,COALESCE(person_id,''),state FROM current_face_assignments")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]faceRecord{}
	for rows.Next() {
		var id, person, state string
		if err := rows.Scan(&id, &person, &state); err != nil {
			return nil, err
		}
		result[id] = faceRecord{ID: id, PersonID: person, State: state}
	}
	return result, rows.Err()
}

func loadPeople(ctx context.Context, database *sql.DB) (map[string]personRecord, error) {
	rows, err := database.QueryContext(ctx, "SELECT id,COALESCE(name,''),is_provisional FROM people")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]personRecord{}
	for rows.Next() {
		var p personRecord
		var provisional int
		if err := rows.Scan(&p.ID, &p.Name, &provisional); err != nil {
			return nil, err
		}
		p.Provisional = provisional == 1
		result[p.ID] = p
	}
	return result, rows.Err()
}

func loadReferenceFaces(ctx context.Context, database *sql.DB) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, "SELECT face_id,person_id FROM current_face_references WHERE reference=1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var f, p string
		if err := rows.Scan(&f, &p); err != nil {
			return nil, err
		}
		result[f] = p
	}
	return result, rows.Err()
}

func loadDispositions(ctx context.Context, database *sql.DB) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, "SELECT face_id,disposition FROM current_face_dispositions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var faceID, disposition string
		if err := rows.Scan(&faceID, &disposition); err != nil {
			return nil, err
		}
		result[faceID] = disposition
	}
	return result, rows.Err()
}

func loadLatestCandidates(ctx context.Context, database *sql.DB) (map[string]candidateRecord, error) {
	rows, err := database.QueryContext(ctx, `SELECT face_id,similarity,margin FROM recognition_candidates rc WHERE created_at=(SELECT MAX(created_at) FROM recognition_candidates WHERE face_id=rc.face_id) AND rank=1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]candidateRecord{}
	for rows.Next() {
		var c candidateRecord
		if err := rows.Scan(&c.FaceID, &c.Similarity, &c.Margin); err != nil {
			return nil, err
		}
		result[c.FaceID] = c
	}
	return result, rows.Err()
}

func loadRecommendations(ctx context.Context, database *sql.DB) (map[string]bool, error) {
	rows, err := database.QueryContext(ctx, "SELECT face_id,person_id FROM reference_recommendations WHERE is_current=1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]bool{}
	for rows.Next() {
		var f, p string
		if err := rows.Scan(&f, &p); err != nil {
			return nil, err
		}
		result[f+"\x00"+p] = true
	}
	return result, rows.Err()
}

func loadPossibleCandidates(ctx context.Context, database *sql.DB) (map[string]bool, map[string]int, error) {
	rows, err := database.QueryContext(ctx, "SELECT DISTINCT face_id FROM possible_candidate_targets WHERE face_id IS NOT NULL")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	result := map[string]bool{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, nil, err
		}
		result[f] = true
	}
	rowsErr := rows.Err()
	if err := rows.Close(); err != nil && rowsErr == nil {
		rowsErr = err
	}
	if rowsErr != nil {
		return nil, nil, rowsErr
	}
	counts := map[string]int{}
	countRows, err := database.QueryContext(ctx, "SELECT face_id,COUNT(*) FROM possible_face_candidates WHERE is_current=1 GROUP BY face_id")
	if err != nil {
		return nil, nil, err
	}
	defer countRows.Close()
	for countRows.Next() {
		var faceID string
		var count int
		if err := countRows.Scan(&faceID, &count); err != nil {
			return nil, nil, err
		}
		counts[faceID] = count
	}
	if err := countRows.Err(); err != nil {
		return nil, nil, err
	}
	return result, counts, nil
}

func loadActiveClusters(ctx context.Context, database *sql.DB) (*ClusteringRun, []clusterRecord, error) {
	var run ClusteringRun
	err := database.QueryRowContext(ctx, "SELECT id,algorithm,algorithm_version,k,similarity_threshold,status FROM clustering_runs WHERE status='active' ORDER BY accepted_at DESC,id DESC LIMIT 1").Scan(&run.ID, &run.Algorithm, &run.AlgorithmVersion, &run.K, &run.SimilarityThreshold, &run.Status)
	if err == sql.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := database.QueryContext(ctx, `SELECT c.id,c.is_mixed,c.review_status,c.purity,c.consistency,c.connectivity,cm.face_id FROM clusters c JOIN cluster_memberships cm ON cm.cluster_id=c.id WHERE c.clustering_run_id=? ORDER BY c.id`, run.ID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	byID := map[string]*clusterRecord{}
	for rows.Next() {
		var id, review, face string
		var mixed int
		var purity, consistency, connectivity sql.NullFloat64
		if err := rows.Scan(&id, &mixed, &review, &purity, &consistency, &connectivity, &face); err != nil {
			return nil, nil, err
		}
		c := byID[id]
		if c == nil {
			c = &clusterRecord{ID: id, Mixed: mixed == 1, ReviewStatus: review, Purity: purity, Consistency: consistency, Connectivity: connectivity}
			byID[id] = c
		}
		c.FaceIDs = append(c.FaceIDs, face)
	}
	result := make([]clusterRecord, 0, len(byID))
	for _, c := range byID {
		result = append(result, *c)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return &run, result, rows.Err()
}

func loadActivePipeline(ctx context.Context, database *sql.DB) (*PipelineMetadata, error) {
	var pipeline PipelineMetadata
	err := database.QueryRowContext(ctx, `SELECT p.id,p.model_family,p.model_version,p.execution_provider,p.embedding_dimension
		FROM pipelines p JOIN analyses a ON a.pipeline_id=p.id
		ORDER BY a.created_at DESC,a.id DESC LIMIT 1`).Scan(&pipeline.ID, &pipeline.ModelFamily, &pipeline.ModelVersion, &pipeline.ExecutionProvider, &pipeline.EmbeddingDimension)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &pipeline, nil
}

func loadOperational(ctx context.Context, database *sql.DB) (Operational, error) {
	o := Operational{JobsByStatus: map[string]int{}, JobItemsByStatus: map[string]int{}, ScanRunsByStatus: map[string]int{}, AnalysesByStatus: map[string]int{}, JobErrorCounts: map[string]int{}}
	if err := groupCounts(ctx, database, "SELECT status,COUNT(*) FROM jobs GROUP BY status", o.JobsByStatus); err != nil {
		return o, err
	}
	if err := groupCounts(ctx, database, "SELECT status,COUNT(*) FROM job_items GROUP BY status", o.JobItemsByStatus); err != nil {
		return o, err
	}
	if err := groupCounts(ctx, database, "SELECT status,COUNT(*) FROM scan_runs GROUP BY status", o.ScanRunsByStatus); err != nil {
		return o, err
	}
	if err := groupCounts(ctx, database, "SELECT status,COUNT(*) FROM analyses GROUP BY status", o.AnalysesByStatus); err != nil {
		return o, err
	}
	if err := groupCounts(ctx, database, "SELECT COALESCE(NULLIF(error_code,''),'none'),COUNT(*) FROM jobs GROUP BY COALESCE(NULLIF(error_code,''),'none')", o.JobErrorCounts); err != nil {
		return o, err
	}
	return o, nil
}

func groupCounts(ctx context.Context, database *sql.DB, query string, target map[string]int) error {
	rows, err := database.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return err
		}
		target[key] = count
	}
	return rows.Err()
}

func buildScopeReport(paths []pathRecord, faces []faceRecord, scope scopeData, assignments map[string]faceRecord, people map[string]personRecord, references map[string]string, dispositions map[string]string, candidates map[string]candidateRecord, recommendations map[string]bool, possibleTargets map[string]bool, possibleRows map[string]int, clusters []clusterRecord) ScopeReport {
	r := ScopeReport{Faces: FaceMetrics{AssignmentStates: map[string]int{}, Dispositions: map[string]int{}}, Recognition: RecognitionMetrics{AssignmentByCandidateAvailability: map[string]map[string]int{}}, Clustering: ClusteringMetrics{ClusterSizeBuckets: map[string]int{}}}
	assetFaces := map[string]int{}
	assetStatuses := map[string]string{}
	assetSet := map[string]bool{}
	for _, f := range faces {
		if scope.FaceIDs[f.ID] {
			assetFaces[f.AssetID]++
		}
	}
	for _, p := range paths {
		if !scope.CollectionIDs[p.CollectionID] {
			continue
		}
		r.Photos.PhotoPaths++
		if !p.Active {
			r.Photos.MissingPaths++
			continue
		}
		assetSet[p.AssetID] = true
		if p.AnalysisStatus != "" {
			assetStatuses[p.AssetID] = p.AnalysisStatus
		}
	}
	r.Photos.PhotoAssets = len(assetSet)
	assetCollections := map[string]map[string]bool{}
	for _, p := range paths {
		if !p.Active {
			continue
		}
		if assetCollections[p.AssetID] == nil {
			assetCollections[p.AssetID] = map[string]bool{}
		}
		assetCollections[p.AssetID][p.CollectionID] = true
	}
	for assetID := range assetSet {
		if len(assetCollections[assetID]) > 1 {
			r.Photos.MultipleCollections++
		}
	}
	for assetID := range assetSet {
		switch assetStatuses[assetID] {
		case "completed":
			r.Photos.AnalyzedAssets++
			r.Photos.AnalysisCompleted++
		case "failed":
			r.Photos.AnalysisFailed++
		case "completed_with_errors":
			r.Photos.AnalyzedAssets++
			r.Photos.AnalysisCompletedWithErrors++
		}
		if assetFaces[assetID] > 0 {
			r.Photos.PhotosWithFaces++
		} else {
			r.Photos.PhotosWithoutFaces++
		}
	}
	for _, f := range faces {
		if !scope.FaceIDs[f.ID] {
			continue
		}
		r.Photos.Faces++
		a := assignments[f.ID]
		state := a.State
		if state == "" {
			state = "unassigned"
		}
		r.Faces.AssignmentStates[state]++
		availability := "without-candidate"
		if candidates[f.ID].FaceID != "" {
			availability = "with-candidate"
		}
		if r.Recognition.AssignmentByCandidateAvailability[availability] == nil {
			r.Recognition.AssignmentByCandidateAvailability[availability] = map[string]int{}
		}
		r.Recognition.AssignmentByCandidateAvailability[availability][state]++
		if a.PersonID != "" {
			r.Faces.AssignedFaces++
		} else {
			r.Faces.UnassignedFaces++
		}
		if candidates[f.ID].FaceID != "" {
			r.Recognition.FacesWithCandidates++
			if state != "assigned-user" && state != "assigned-system" {
				r.Recognition.CandidateUnresolvedFaces++
			}
		} else {
			r.Recognition.FacesWithoutCandidates++
		}
		if c := candidates[f.ID]; c.FaceID != "" {
			r.Recognition.AverageTopSimilarity += c.Similarity
			r.Recognition.AverageTopMargin += c.Margin
		}
		if references[f.ID] != "" {
			r.People.ReferenceFaces++
		}
		if disposition := dispositions[f.ID]; disposition != "" {
			r.Faces.Dispositions[disposition]++
		} else {
			r.Faces.Dispositions["none"]++
		}
	}
	if r.Photos.PhotosWithFaces > 0 {
		r.Photos.AverageFacesPerPhoto = float64(r.Photos.Faces) / float64(r.Photos.PhotosWithFaces)
	}
	if r.Photos.PhotoAssets > 0 {
		r.Photos.FacePhotoPercentage = float64(r.Photos.PhotosWithFaces) * 100 / float64(r.Photos.PhotoAssets)
	}
	if r.Recognition.FacesWithCandidates > 0 {
		r.Recognition.AverageTopSimilarity /= float64(r.Recognition.FacesWithCandidates)
		r.Recognition.AverageTopMargin /= float64(r.Recognition.FacesWithCandidates)
	}
	if r.Photos.Faces > 0 {
		r.Recognition.CandidateCoveragePercentage = float64(r.Recognition.FacesWithCandidates) * 100 / float64(r.Photos.Faces)
	}
	linked := map[string]bool{}
	user := map[string]bool{}
	system := map[string]bool{}
	prov := map[string]bool{}
	for _, f := range faces {
		if !scope.FaceIDs[f.ID] {
			continue
		}
		a := assignments[f.ID]
		if a.PersonID != "" {
			linked[a.PersonID] = true
			switch a.State {
			case "assigned-user":
				user[a.PersonID] = true
			case "assigned-system":
				system[a.PersonID] = true
			case "provisional":
				prov[a.PersonID] = true
			}
		}
	}
	for id, p := range people {
		if linked[id] {
			r.People.PeopleWithFaces++
			if p.Provisional {
				r.People.ProvisionalPeople++
			}
			if p.Name != "" {
				r.People.NamedPeople++
			} else {
				r.People.UnnamedPeople++
			}
		} else if p.Provisional {
			r.People.ProvisionalPeopleWithoutFaces++
		}
	}
	r.People.PeopleRecords = len(people)
	r.People.PeopleWithoutFaces = len(people) - r.People.PeopleWithFaces
	r.People.ProvisionalPeopleWithFaces = r.People.ProvisionalPeople
	r.People.PeopleWithUserFaces = len(user)
	r.People.PeopleWithSystemFaces = len(system)
	r.People.PeopleWithProvisionalFaces = len(prov)

	peopleClusters := map[string]map[string]bool{}
	peopleFaces := map[string]int{}
	clusterPeopleCounts := map[string]int{}
	clusterFaceCounts := map[string]int{}
	clusterMixed := map[string]bool{}
	for _, c := range clusters {
		people := map[string]bool{}
		facesInScope := 0
		for _, faceID := range c.FaceIDs {
			if !scope.FaceIDs[faceID] {
				continue
			}
			facesInScope++
			assignment := assignments[faceID]
			if assignment.PersonID != "" {
				people[assignment.PersonID] = true
				if peopleClusters[assignment.PersonID] == nil {
					peopleClusters[assignment.PersonID] = map[string]bool{}
				}
				peopleClusters[assignment.PersonID][c.ID] = true
				peopleFaces[assignment.PersonID]++
			}
		}
		if facesInScope == 0 {
			continue
		}
		clusterFaceCounts[c.ID] = facesInScope
		clusterPeopleCounts[c.ID] = len(people)
		clusterMixed[c.ID] = c.Mixed
	}
	peopleHistogramCounts := map[int]int{}
	peopleHistogramFaces := map[int]int{}
	for personID, clustersForPerson := range peopleClusters {
		count := len(clustersForPerson)
		if count > 1 {
			peopleHistogramCounts[count]++
			peopleHistogramFaces[count] += peopleFaces[personID]
		}
	}
	r.People.PeopleClusterHistogram = makeHistogram(peopleHistogramCounts, peopleHistogramFaces, r.People.PeopleWithFaces, true)
	refPeople := map[string]bool{}
	for face, person := range references {
		if scope.FaceIDs[face] {
			refPeople[person] = true
		}
	}
	r.People.PeopleWithReferences = len(refPeople)
	if len(refPeople) > 0 {
		referenceCounts := map[string]int{}
		for faceID, personID := range references {
			if scope.FaceIDs[faceID] {
				referenceCounts[personID]++
			}
		}
		for _, count := range referenceCounts {
			r.People.AverageReferenceFacesPerPerson += float64(count)
			if count > r.People.MaximumReferenceFacesPerPerson {
				r.People.MaximumReferenceFacesPerPerson = count
			}
		}
		r.People.AverageReferenceFacesPerPerson /= float64(len(referenceCounts))
	}
	r.Recognition.ReferenceRecommendations = 0
	recPeople := map[string]bool{}
	for key := range recommendations {
		parts := strings.SplitN(key, "\x00", 2)
		if len(parts) == 2 && scope.FaceIDs[parts[0]] {
			r.Recognition.ReferenceRecommendations++
			recPeople[parts[1]] = true
		}
	}
	r.Recognition.RecommendationPeople = len(recPeople)
	for f := range possibleTargets {
		if scope.FaceIDs[f] {
			r.Recognition.PossibleCandidateTargets++
		}
	}
	for faceID, count := range possibleRows {
		if scope.FaceIDs[faceID] {
			r.Recognition.PossibleCandidateRows += count
		}
	}
	clusterSizes := []int{}
	for _, c := range clusters {
		members := 0
		scopeMembers := 0
		for _, id := range c.FaceIDs {
			members++
			if scope.FaceIDs[id] {
				scopeMembers++
			}
		}
		if scopeMembers == 0 {
			continue
		}
		r.Clustering.ActiveClusters++
		if scopeMembers == 1 {
			r.Clustering.SingletonClusters++
		} else {
			r.Clustering.MultiFaceClusters++
		}
		if c.Mixed {
			r.Clustering.MixedClusters++
			r.Clustering.FacesInMixedClusters += scopeMembers
		}
		if c.ReviewStatus == "needs-review" {
			r.Clustering.FacesInReviewClusters += scopeMembers
		}
		for _, id := range c.FaceIDs {
			if scope.FaceIDs[id] && assignments[id].PersonID == "" {
				r.Clustering.FacesWithoutCurrentAssignment++
			}
		}
		if scopeMembers > r.Clustering.LargestCluster {
			r.Clustering.LargestCluster = scopeMembers
		}
		r.Clustering.AverageClusterSize += float64(scopeMembers)
		clusterSizes = append(clusterSizes, scopeMembers)
		if c.Purity.Valid {
			r.Clustering.AveragePurity += c.Purity.Float64
		}
		if c.Consistency.Valid {
			r.Clustering.AverageConsistency += c.Consistency.Float64
		}
		if c.Connectivity.Valid {
			r.Clustering.AverageConnectivity += c.Connectivity.Float64
		}
		bucket := "1"
		if scopeMembers >= 2 && scopeMembers <= 5 {
			bucket = "2-5"
		} else if scopeMembers <= 20 {
			bucket = "6-20"
		} else if scopeMembers <= 100 {
			bucket = "21-100"
		} else {
			bucket = "101+"
		}
		r.Clustering.ClusterSizeBuckets[bucket]++
	}
	if r.Clustering.ActiveClusters > 0 {
		r.Clustering.AverageClusterSize /= float64(r.Clustering.ActiveClusters)
		r.Clustering.AveragePurity /= float64(r.Clustering.ActiveClusters)
		r.Clustering.AverageConsistency /= float64(r.Clustering.ActiveClusters)
		r.Clustering.AverageConnectivity /= float64(r.Clustering.ActiveClusters)
	}
	sort.Ints(clusterSizes)
	if len(clusterSizes) > 0 {
		middle := len(clusterSizes) / 2
		if len(clusterSizes)%2 == 0 {
			r.Clustering.MedianClusterSize = float64(clusterSizes[middle-1]+clusterSizes[middle]) / 2
		} else {
			r.Clustering.MedianClusterSize = float64(clusterSizes[middle])
		}
	}
	clusterPeople := map[string]map[string]bool{}
	for _, c := range clusters {
		for _, id := range c.FaceIDs {
			if !scope.FaceIDs[id] {
				continue
			}
			a := assignments[id]
			if a.PersonID != "" {
				if clusterPeople[a.PersonID] == nil {
					clusterPeople[a.PersonID] = map[string]bool{}
				}
				clusterPeople[a.PersonID][c.ID] = true
			}
		}
	}
	for _, clusters := range clusterPeople {
		if len(clusters) > 1 {
			r.People.PeopleInMultipleClusters++
			r.Clustering.PeopleInMultipleClusters++
		} else {
			r.People.PeopleInOneCluster++
			r.Clustering.PeopleInOneCluster++
		}
	}
	peoplePerMultiFace := map[int]int{}
	peoplePerMixed := map[int]int{}
	for clusterID, peopleCount := range clusterPeopleCounts {
		if clusterFaceCounts[clusterID] > 1 {
			peoplePerMultiFace[peopleCount]++
		}
		if clusterMixed[clusterID] {
			peoplePerMixed[peopleCount]++
		}
	}
	r.Clustering.PeoplePerMultiFaceCluster = makeHistogram(peoplePerMultiFace, nil, r.Clustering.MultiFaceClusters, true)
	r.Clustering.PeoplePerMixedCluster = makeHistogram(peoplePerMixed, nil, r.Clustering.MixedClusters, true)
	r.Clustering.FacesPerCluster = makeFaceClusterHistogram(clusterFaceCounts)
	return r
}

func makeHistogram(counts, faceTotals map[int]int, denominator int, omitOne bool) []HistogramBucket {
	values := make([]int, 0, len(counts))
	for value := range counts {
		if omitOne && value == 1 {
			continue
		}
		values = append(values, value)
	}
	sort.Ints(values)
	result := make([]HistogramBucket, 0, len(values))
	for _, value := range values {
		bucket := HistogramBucket{Label: fmt.Sprint(value), Count: counts[value]}
		if faceTotals != nil {
			bucket.Faces = faceTotals[value]
		}
		if denominator > 0 {
			bucket.Percentage = float64(bucket.Count) * 100 / float64(denominator)
		}
		result = append(result, bucket)
	}
	return result
}

func makeFaceClusterHistogram(clusterFaceCounts map[string]int) []HistogramBucket {
	counts := map[int]int{}
	for _, faces := range clusterFaceCounts {
		counts[faces]++
	}
	if len(counts) == 0 {
		return nil
	}
	values := make([]int, 0, len(counts))
	for value := range counts {
		values = append(values, value)
	}
	sort.Ints(values)

	// Keep isolated values above the low-count range visible. A gap at least
	// half the preceding size identifies the large outliers without tying the
	// report to today's maximum cluster size.
	outliers := map[int]bool{}
	for i := 1; i < len(values); i++ {
		previous := values[i-1]
		if values[i] > 16 && values[i]-previous >= reportMaxInt(16, previous/2) {
			outliers[values[i]] = true
		}
	}

	high := []HistogramBucket{}
	rangeCounts := map[string]int{}
	for _, value := range values {
		if value <= 16 || outliers[value] {
			continue
		}
		lower, upper := logarithmicRange(value)
		label := fmt.Sprintf("%d-%d", lower, upper)
		rangeCounts[label] += counts[value]
	}
	rangeLabels := make([]string, 0, len(rangeCounts))
	for label := range rangeCounts {
		rangeLabels = append(rangeLabels, label)
	}
	sort.Slice(rangeLabels, func(i, j int) bool {
		return parseRangeLower(rangeLabels[i]) < parseRangeLower(rangeLabels[j])
	})
	for _, label := range rangeLabels {
		high = append(high, HistogramBucket{Label: label, Count: rangeCounts[label]})
	}
	for _, value := range values {
		if outliers[value] {
			high = append(high, HistogramBucket{Label: fmt.Sprint(value), Count: counts[value]})
		}
	}
	sort.Slice(high, func(i, j int) bool {
		return parseRangeLower(high[i].Label) < parseRangeLower(high[j].Label)
	})

	lowValues := []int{}
	for _, value := range values {
		if value <= 16 {
			lowValues = append(lowValues, value)
		}
	}
	maxBuckets := 15
	lowSlots := maxBuckets - len(high)
	low := []HistogramBucket{}
	if lowSlots >= len(lowValues) {
		for _, value := range lowValues {
			low = append(low, HistogramBucket{Label: fmt.Sprint(value), Count: counts[value]})
		}
	} else if lowSlots > 0 {
		keep := lowSlots - 1
		for _, value := range lowValues[:keep] {
			low = append(low, HistogramBucket{Label: fmt.Sprint(value), Count: counts[value]})
		}
		start := lowValues[keep]
		total := 0
		for _, value := range lowValues[keep:] {
			total += counts[value]
		}
		low = append(low, HistogramBucket{Label: fmt.Sprintf("%d-16", start), Count: total})
	}

	result := append(low, high...)
	for i := range result {
		result[i].Percentage = float64(result[i].Count) * 100 / float64(len(clusterFaceCounts))
	}
	return result
}

func logarithmicRange(value int) (int, int) {
	lower := 17
	upper := 32
	for value > upper {
		lower = upper + 1
		upper *= 2
	}
	return lower, upper
}

func parseRangeLower(label string) int {
	var lower int
	if _, err := fmt.Sscanf(label, "%d", &lower); err != nil {
		return 0
	}
	return lower
}

func reportMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func buildCrossCollection(clusters []clusterRecord, faces []faceRecord, paths []pathRecord, scope scopeData, collections []Collection) CrossCollection {
	faceAsset := map[string]string{}
	for _, f := range faces {
		faceAsset[f.ID] = f.AssetID
	}
	assetCollections := map[string]map[string]bool{}
	collectionNames := map[string]string{}
	for _, collection := range collections {
		collectionNames[collection.ID] = collection.Name
	}
	for _, p := range paths {
		if p.Active && scope.CollectionIDs[p.CollectionID] {
			if assetCollections[p.AssetID] == nil {
				assetCollections[p.AssetID] = map[string]bool{}
			}
			assetCollections[p.AssetID][p.CollectionID] = true
		}
	}
	result := CrossCollection{ClustersByCollectionCount: map[string]int{}, CombinationCounts: map[string]int{}}
	for _, c := range clusters {
		set := map[string]bool{}
		memberCount := 0
		for _, id := range c.FaceIDs {
			if cols := assetCollections[faceAsset[id]]; len(cols) > 0 {
				memberCount++
				for col := range cols {
					set[col] = true
				}
			}
		}
		if memberCount == 0 {
			continue
		}
		key := fmt.Sprint(len(set))
		result.ClustersByCollectionCount[key]++
		if len(set) > 1 {
			result.CrossCollectionClusters++
			result.FacesInCrossCollectionClusters += memberCount
		}
		names := make([]string, 0, len(set))
		for id := range set {
			name := collectionNames[id]
			if name == "" {
				name = id
			}
			names = append(names, name)
		}
		sort.Strings(names)
		result.CombinationCounts[strings.Join(names, ", ")]++
	}
	return result
}

func placeholders(n int) string { return strings.TrimRight(strings.Repeat("?,", n), ",") }
func stringsToAny(values []string) []any {
	result := make([]any, len(values))
	for i, v := range values {
		result[i] = v
	}
	return result
}
func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	for _, v := range values {
		seen[v] = true
	}
	result := make([]string, 0, len(seen))
	for v := range seen {
		result = append(result, v)
	}
	return result
}
