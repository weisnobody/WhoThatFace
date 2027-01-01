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
	ClusterOverlaps                  []ClusterOverlap        `json:"cluster_overlaps"`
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
	purity, consistency, connectivity float64
}

func CompareRuns(ctx context.Context, database *sql.DB, baseID, candidateID string) (Comparison, error) {
	base, baseClusters, baseInput, err := readComparisonRun(ctx, database, baseID)
	if err != nil {
		return Comparison{}, err
	}
	candidate, candidateClusters, candidateInput, err := readComparisonRun(ctx, database, candidateID)
	if err != nil {
		return Comparison{}, err
	}
	result := Comparison{BaseRun: base, CandidateRun: candidate, InputFaceCounts: map[string]int{"base": len(baseInput), "candidate": len(candidateInput)}, BaseClusters: len(baseClusters), CandidateClusters: len(candidateClusters), BaseClusterSizeDistribution: map[int]int{}, CandidateClusterSizeDistribution: map[int]int{}}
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
		result.Warnings = append(result.Warnings, "run configuration differs")
	}
	if base.Status == "failed" || candidate.Status == "failed" {
		result.Warnings = append(result.Warnings, "one or both runs failed")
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
		}
	}
	for face := range baseSet {
		if _, ok := candidateSet[face]; !ok {
			result.NoLongerClusteredFaces++
			continue
		}
		left, lok := baseByFace[face]
		right, rok := candidateByFace[face]
		if !lok || !rok {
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
	rows, err := db.QueryContext(ctx, `SELECT c.cluster_key,c.is_mixed,COALESCE(c.purity,0),COALESCE(c.consistency,0),COALESCE(c.connectivity,0),COALESCE(cm.face_id,'') FROM clusters c LEFT JOIN cluster_memberships cm ON cm.cluster_id=c.id WHERE c.clustering_run_id=? ORDER BY c.cluster_key,cm.face_id`, id)
	if err != nil {
		return run, nil, nil, err
	}
	defer rows.Close()
	var clusters []comparisonCluster
	for rows.Next() {
		var key, face string
		var mixed int
		var purity, consistency, connectivity float64
		if err := rows.Scan(&key, &mixed, &purity, &consistency, &connectivity, &face); err != nil {
			return run, nil, nil, err
		}
		if len(clusters) == 0 || clusters[len(clusters)-1].key != key {
			clusters = append(clusters, comparisonCluster{key: key, faces: map[string]struct{}{}, mixed: mixed != 0, purity: purity, consistency: consistency, connectivity: connectivity})
		}
		if face != "" {
			clusters[len(clusters)-1].faces[face] = struct{}{}
			clusters[len(clusters)-1].size++
		}
	}
	return run, clusters, inputs, rows.Err()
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
