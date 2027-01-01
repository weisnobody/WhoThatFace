package clustering

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
)

type ClusterOverlap struct {
	BaseClusterKey      string  `json:"base_cluster_key"`
	CandidateClusterKey string  `json:"candidate_cluster_key"`
	Intersection        int     `json:"intersection"`
	Jaccard             float64 `json:"jaccard"`
	BaseSize            int     `json:"base_size"`
	CandidateSize       int     `json:"candidate_size"`
}

type FaceMovement struct {
	FaceID                string `json:"face_id"`
	SourceClusterKey      string `json:"source_cluster_key,omitempty"`
	DestinationClusterKey string `json:"destination_cluster_key,omitempty"`
	SourceSize            int    `json:"source_size"`
	DestinationSize       int    `json:"destination_size"`
	Classification        string `json:"classification"`
}

type ProposedPersonChange struct {
	BaseClusterKey      string `json:"base_cluster_key"`
	CandidateClusterKey string `json:"candidate_cluster_key"`
	BasePersonID        string `json:"base_person_id,omitempty"`
	CandidatePersonID   string `json:"candidate_person_id,omitempty"`
	Intersection        int    `json:"intersection"`
}

type Comparison struct {
	BaseRun                          clusteringComparisonRun `json:"base_run"`
	CandidateRun                     clusteringComparisonRun `json:"candidate_run"`
	Warnings                         []string                `json:"compatibility_warnings,omitempty"`
	InputFaceCounts                  map[string]int          `json:"input_face_counts"`
	CommonFaces                      int                     `json:"common_faces"`
	FacesOnlyInBase                  int                     `json:"faces_only_in_base"`
	FacesOnlyInCandidate             int                     `json:"faces_only_in_candidate"`
	BaseClusters                     int                     `json:"base_clusters"`
	CandidateClusters                int                     `json:"candidate_clusters"`
	BaseSingletons                   int                     `json:"base_singletons"`
	CandidateSingletons              int                     `json:"candidate_singletons"`
	BaseMultiFaceClusters            int                     `json:"base_multi_face_clusters"`
	CandidateMultiFaceClusters       int                     `json:"candidate_multi_face_clusters"`
	BaseMixedClusters                int                     `json:"base_mixed_clusters"`
	CandidateMixedClusters           int                     `json:"candidate_mixed_clusters"`
	BaseClusterSizeDistribution      map[int]int             `json:"base_cluster_size_distribution"`
	CandidateClusterSizeDistribution map[int]int             `json:"candidate_cluster_size_distribution"`
	BaseAveragePurity                float64                 `json:"base_average_purity"`
	CandidateAveragePurity           float64                 `json:"candidate_average_purity"`
	BaseAverageConsistency           float64                 `json:"base_average_consistency"`
	CandidateAverageConsistency      float64                 `json:"candidate_average_consistency"`
	BaseAverageConnectivity          float64                 `json:"base_average_connectivity"`
	CandidateAverageConnectivity     float64                 `json:"candidate_average_connectivity"`
	BaseProposedPersonClusters       int                     `json:"base_proposed_person_clusters"`
	CandidateProposedPersonClusters  int                     `json:"candidate_proposed_person_clusters"`
	BaseAssignmentEvents             int                     `json:"base_assignment_events"`
	CandidateAssignmentEvents        int                     `json:"candidate_assignment_events"`
	ClusterOverlaps                  []ClusterOverlap        `json:"cluster_overlaps"`
	ProposedPersonChanges            []ProposedPersonChange  `json:"proposed_person_changes"`
	Splits                           int                     `json:"splits"`
	Merges                           int                     `json:"merges"`
	UnchangedFaces                   int                     `json:"unchanged_faces"`
	MovedFaces                       int                     `json:"moved_faces"`
	NewlyClusteredFaces              int                     `json:"newly_clustered_faces"`
	NoLongerClusteredFaces           int                     `json:"no_longer_clustered_faces"`
	Movements                        []FaceMovement          `json:"face_movements"`
}

type clusteringComparisonRun struct {
	ID                   string  `json:"id"`
	Status               string  `json:"status"`
	Algorithm            string  `json:"algorithm"`
	AlgorithmVersion     string  `json:"algorithm_version"`
	K                    int     `json:"k"`
	SimilarityThreshold  float64 `json:"similarity_threshold"`
	NeighborSearchMethod string  `json:"neighbor_search_method"`
	CandidateScope       string  `json:"candidate_scope"`
}
type comparisonCluster struct {
	key                               string
	faces                             map[string]struct{}
	size                              int
	mixed                             bool
	proposedPerson                    string
	purity, consistency, connectivity float64
}

func CompareRuns(ctx context.Context, database *sql.DB, baseID, candidateID string) (Comparison, error) {
	// Historical metrics intentionally read only clustering_runs, clusters,
	// memberships, and run-linked assignment events. Current assignment and
	// disposition projections are not used to retroactively rewrite a run.
	base, baseClusters, baseInput, err := readComparisonRun(ctx, database, baseID)
	if err != nil {
		return Comparison{}, err
	}
	candidate, candidateClusters, candidateInput, err := readComparisonRun(ctx, database, candidateID)
	if err != nil {
		return Comparison{}, err
	}
	result := Comparison{BaseRun: base, CandidateRun: candidate, InputFaceCounts: map[string]int{"base": len(baseInput), "candidate": len(candidateInput)}, BaseClusters: len(baseClusters), CandidateClusters: len(candidateClusters), BaseClusterSizeDistribution: map[int]int{}, CandidateClusterSizeDistribution: map[int]int{}}
	result.BaseProposedPersonClusters, result.BaseAssignmentEvents, err = runPersistedCounts(ctx, database, baseID)
	if err != nil {
		return Comparison{}, err
	}
	result.CandidateProposedPersonClusters, result.CandidateAssignmentEvents, err = runPersistedCounts(ctx, database, candidateID)
	if err != nil {
		return Comparison{}, err
	}
	baseSet, candidateSet := setOf(baseInput), setOf(candidateInput)
	for face := range baseSet {
		if _, ok := candidateSet[face]; ok {
			result.CommonFaces++
		} else {
			result.FacesOnlyInBase++
		}
	}
	for face := range candidateSet {
		if _, ok := baseSet[face]; !ok {
			result.FacesOnlyInCandidate++
		}
	}
	if base.AlgorithmVersion != candidate.AlgorithmVersion || base.K != candidate.K || base.SimilarityThreshold != candidate.SimilarityThreshold || base.NeighborSearchMethod != candidate.NeighborSearchMethod {
		result.Warnings = append(result.Warnings, "run configuration differs: algorithm, k, threshold, or search method")
	}
	if base.CandidateScope != candidate.CandidateScope {
		result.Warnings = append(result.Warnings, "candidate scope differs")
	}
	if len(baseInput) != result.CommonFaces || len(candidateInput) != result.CommonFaces {
		result.Warnings = append(result.Warnings, "input face sets differ; comparison uses common faces for overlap metrics")
	}
	if base.Status != "completed" && base.Status != "active" && base.Status != "superseded" {
		result.Warnings = append(result.Warnings, fmt.Sprintf("base run status is %s", base.Status))
	}
	if candidate.Status != "completed" && candidate.Status != "active" && candidate.Status != "superseded" {
		result.Warnings = append(result.Warnings, fmt.Sprintf("candidate run status is %s", candidate.Status))
	}
	for _, cluster := range baseClusters {
		result.BaseClusterSizeDistribution[cluster.size]++
		if cluster.size == 1 {
			result.BaseSingletons++
		} else {
			result.BaseMultiFaceClusters++
		}
		if cluster.mixed {
			result.BaseMixedClusters++
		}
	}
	for _, cluster := range candidateClusters {
		result.CandidateClusterSizeDistribution[cluster.size]++
		if cluster.size == 1 {
			result.CandidateSingletons++
		} else {
			result.CandidateMultiFaceClusters++
		}
		if cluster.mixed {
			result.CandidateMixedClusters++
		}
	}
	for _, cluster := range baseClusters {
		result.BaseAveragePurity += cluster.purity
		result.BaseAverageConsistency += cluster.consistency
		result.BaseAverageConnectivity += cluster.connectivity
	}
	for _, cluster := range candidateClusters {
		result.CandidateAveragePurity += cluster.purity
		result.CandidateAverageConsistency += cluster.consistency
		result.CandidateAverageConnectivity += cluster.connectivity
	}
	if len(baseClusters) > 0 {
		n := float64(len(baseClusters))
		result.BaseAveragePurity /= n
		result.BaseAverageConsistency /= n
		result.BaseAverageConnectivity /= n
	}
	if len(candidateClusters) > 0 {
		n := float64(len(candidateClusters))
		result.CandidateAveragePurity /= n
		result.CandidateAverageConsistency /= n
		result.CandidateAverageConnectivity /= n
	}
	baseByFace, candidateByFace := indexClusters(baseClusters), indexClusters(candidateClusters)
	for _, left := range baseClusters {
		for _, right := range candidateClusters {
			intersection := 0
			for face := range left.faces {
				if _, ok := right.faces[face]; ok && baseSet[face] && candidateSet[face] {
					intersection++
				}
			}
			if intersection == 0 {
				continue
			}
			union := left.size + right.size - intersection
			result.ClusterOverlaps = append(result.ClusterOverlaps, ClusterOverlap{left.key, right.key, intersection, float64(intersection) / float64(union), left.size, right.size})
			if left.proposedPerson != right.proposedPerson {
				result.ProposedPersonChanges = append(result.ProposedPersonChanges, ProposedPersonChange{left.key, right.key, left.proposedPerson, right.proposedPerson, intersection})
			}
		}
	}
	for face := range baseSet {
		if _, ok := candidateSet[face]; !ok {
			result.NoLongerClusteredFaces++
			if cluster, exists := baseByFace[face]; exists {
				result.Movements = append(result.Movements, FaceMovement{face, cluster.key, "", cluster.size, 0, "no-longer-clustered"})
			}
			continue
		}
		left, lok := baseByFace[face]
		right, rok := candidateByFace[face]
		if !lok || !rok {
			if lok {
				result.Movements = append(result.Movements, FaceMovement{face, left.key, "", left.size, 0, "no-longer-clustered"})
			}
			if rok {
				result.Movements = append(result.Movements, FaceMovement{face, "", right.key, 0, right.size, "newly-clustered"})
			}
			continue
		}
		class := "unchanged"
		if left.key != right.key {
			class = "moved"
			result.MovedFaces++
		} else {
			result.UnchangedFaces++
		}
		result.Movements = append(result.Movements, FaceMovement{face, left.key, right.key, left.size, right.size, class})
	}
	for face := range candidateSet {
		if _, ok := baseSet[face]; !ok {
			result.NewlyClusteredFaces++
			if cluster, exists := candidateByFace[face]; exists {
				result.Movements = append(result.Movements, FaceMovement{face, "", cluster.key, 0, cluster.size, "newly-clustered"})
			}
		}
	}
	for _, left := range baseClusters {
		count := 0
		for _, right := range candidateClusters {
			if overlap(left, right, baseSet, candidateSet) > 0 {
				count++
			}
		}
		if count > 1 {
			result.Splits++
		}
	}
	for _, right := range candidateClusters {
		count := 0
		for _, left := range baseClusters {
			if overlap(left, right, baseSet, candidateSet) > 0 {
				count++
			}
		}
		if count > 1 {
			result.Merges++
		}
	}
	sort.Slice(result.Movements, func(i, j int) bool { return result.Movements[i].FaceID < result.Movements[j].FaceID })
	return result, nil
}

func readComparisonRun(ctx context.Context, db *sql.DB, id string) (clusteringComparisonRun, []comparisonCluster, []string, error) {
	var run clusteringComparisonRun
	var input string
	err := db.QueryRowContext(ctx, `SELECT id,status,algorithm,algorithm_version,k,similarity_threshold,neighbor_search_method,candidate_scope,input_face_set_json FROM clustering_runs WHERE id = ?`, id).Scan(&run.ID, &run.Status, &run.Algorithm, &run.AlgorithmVersion, &run.K, &run.SimilarityThreshold, &run.NeighborSearchMethod, &run.CandidateScope, &input)
	if err != nil {
		return run, nil, nil, err
	}
	var inputs []string
	if err := json.Unmarshal([]byte(input), &inputs); err != nil {
		return run, nil, nil, fmt.Errorf("decode input faces for run %q: %w", id, err)
	}
	rows, err := db.QueryContext(ctx, `SELECT c.cluster_key,COALESCE(c.proposed_person_id,''),c.is_mixed,COALESCE(c.purity,0),COALESCE(c.consistency,0),COALESCE(c.connectivity,0),COALESCE(cm.face_id,'') FROM clusters c LEFT JOIN cluster_memberships cm ON cm.cluster_id=c.id WHERE c.clustering_run_id=? ORDER BY c.cluster_key,cm.face_id`, id)
	if err != nil {
		return run, nil, nil, err
	}
	defer rows.Close()
	var clusters []comparisonCluster
	for rows.Next() {
		var key, proposedPerson, face string
		var mixed int
		var purity, consistency, connectivity float64
		if err := rows.Scan(&key, &proposedPerson, &mixed, &purity, &consistency, &connectivity, &face); err != nil {
			return run, nil, nil, err
		}
		if len(clusters) == 0 || clusters[len(clusters)-1].key != key {
			clusters = append(clusters, comparisonCluster{key: key, faces: map[string]struct{}{}, mixed: mixed != 0, proposedPerson: proposedPerson, purity: purity, consistency: consistency, connectivity: connectivity})
		}
		if face != "" {
			clusters[len(clusters)-1].faces[face] = struct{}{}
			clusters[len(clusters)-1].size++
		}
	}
	return run, clusters, inputs, rows.Err()
}

func runPersistedCounts(ctx context.Context, db *sql.DB, runID string) (int, int, error) {
	var proposed, assignments int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clusters WHERE clustering_run_id = ? AND proposed_person_id IS NOT NULL`, runID).Scan(&proposed)
	if err != nil {
		return 0, 0, err
	}
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assignment_events WHERE clustering_run_id = ?`, runID).Scan(&assignments)
	return proposed, assignments, err
}
func setOf(values []string) map[string]bool {
	result := map[string]bool{}
	for _, value := range values {
		result[value] = true
	}
	return result
}
func indexClusters(clusters []comparisonCluster) map[string]comparisonCluster {
	result := map[string]comparisonCluster{}
	for _, cluster := range clusters {
		for face := range cluster.faces {
			result[face] = cluster
		}
	}
	return result
}
func overlap(left, right comparisonCluster, base, candidate map[string]bool) int {
	n := 0
	for face := range left.faces {
		if _, present := right.faces[face]; present && base[face] && candidate[face] {
			n++
		}
	}
	return n
}
