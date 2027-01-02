package clustering

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
)

type PersonRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PersonPair struct {
	Base *PersonRef `json:"base,omitempty"`
	Comp *PersonRef `json:"comp,omitempty"`
}

type PeopleCategories struct {
	Same    []string `json:"same,omitempty"`
	Partial []string `json:"partial,omitempty"`
	Extra   []string `json:"extra,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Base    []string `json:"base,omitempty"`
	Comp    []string `json:"comp,omitempty"`
}

type AssignmentStats struct {
	AssignedFaces            int `json:"assigned_faces"`
	ProvisionalFaces         int `json:"provisional_faces"`
	SystemFaces              int `json:"system_faces"`
	UserFaces                int `json:"user_faces"`
	MultiPersonClusters      int `json:"multi_person_clusters"`
	MultiProvisionalClusters int `json:"multi_provisional_clusters"`
	MultiSystemClusters      int `json:"multi_system_clusters"`
	MultiUserClusters        int `json:"multi_user_clusters"`
}

type ClusterOverlap struct {
	BaseClusterKey string           `json:"base_cluster_key"`
	CompClusterKey string           `json:"comp_cluster_key"`
	BaseClusterID  string           `json:"base_cluster_id"`
	CompClusterID  string           `json:"comp_cluster_id"`
	Faces          int              `json:"faces"`
	Jaccard        float64          `json:"jaccard"`
	BaseFaces      int              `json:"base_faces"`
	CompFaces      int              `json:"comp_faces"`
	BasePeople     int              `json:"base_people"`
	CompPeople     int              `json:"comp_people"`
	People         PeopleCategories `json:"people,omitempty"`
	Result         string           `json:"result"`
}

type FaceMovement struct {
	FaceID                string     `json:"face_id"`
	SourceClusterKey      string     `json:"source_cluster_key,omitempty"`
	DestinationClusterKey string     `json:"destination_cluster_key,omitempty"`
	BaseClusterID         string     `json:"base_cluster_id,omitempty"`
	CompClusterID         string     `json:"comp_cluster_id,omitempty"`
	SourceSize            int        `json:"source_size"`
	DestinationSize       int        `json:"destination_size"`
	Classification        string     `json:"classification"`
	Person                PersonPair `json:"person"`
}

type ProposedPersonChange struct {
	BaseClusterKey string           `json:"base_cluster_key"`
	CompClusterKey string           `json:"comp_cluster_key"`
	BaseClusterID  string           `json:"base_cluster_id"`
	CompClusterID  string           `json:"comp_cluster_id"`
	BasePersonID   string           `json:"base_person_id,omitempty"`
	CompPersonID   string           `json:"comp_person_id,omitempty"`
	Faces          int              `json:"faces"`
	BasePersonName string           `json:"base_person_name,omitempty"`
	CompPersonName string           `json:"comp_person_name,omitempty"`
	People         PeopleCategories `json:"people,omitempty"`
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
	SameClusters                     int                     `json:"same_clusters"`
	NewClusters                      int                     `json:"new_clusters"`
	NotUsedClusters                  int                     `json:"not_used_clusters"`
	ClustersSame                     int                     `json:"clusters_same"`
	ClustersOut                      int                     `json:"clusters_out"`
	ClustersIn                       int                     `json:"clusters_in"`
	FaceChangeSame                   int                     `json:"face_change_same_clusters"`
	FaceChangePartial                int                     `json:"face_change_partial_clusters"`
	FaceChangeExtra                  int                     `json:"face_change_extra_clusters"`
	FaceChangeChanged                int                     `json:"face_change_changed_clusters"`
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
	BaseAssignmentStats              AssignmentStats         `json:"base_assignment_stats"`
	CandidateAssignmentStats         AssignmentStats         `json:"candidate_assignment_stats"`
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

func (c Comparison) MarshalJSON() ([]byte, error) {
	type runPair struct {
		Base clusteringComparisonRun `json:"base"`
		Comp clusteringComparisonRun `json:"comp"`
	}
	type runComparison struct {
		Faces                   int             `json:"faces"`
		FacesOnlyIn             int             `json:"faces_only_in"`
		Clusters                int             `json:"clusters"`
		Singletons              int             `json:"singletons"`
		MultiFaceClusters       int             `json:"multi_face_clusters"`
		MixedClusters           int             `json:"mixed_clusters"`
		ClusterSizeDistribution map[int]int     `json:"cluster_size_distribution"`
		AveragePurity           float64         `json:"average_purity"`
		AverageConsistency      float64         `json:"average_consistency"`
		AverageConnectivity     float64         `json:"average_connectivity"`
		ProposedPersonClusters  int             `json:"proposed_person_clusters"`
		Assignments             int             `json:"assignments"`
		AssignmentStats         AssignmentStats `json:"assignment_stats"`
	}
	type overview struct {
		TotalFaces        int `json:"total_faces"`
		CommonFaces       int `json:"common_faces"`
		FacesOnlyInBase   int `json:"faces_only_in_base"`
		FacesOnlyInComp   int `json:"faces_only_in_comp"`
		UnchangedFaces    int `json:"unchanged_faces"`
		MovedFaces        int `json:"moved_faces"`
		NewlyClustered    int `json:"newly_clustered"`
		NoLongerClustered int `json:"no_longer_clustered"`
		Splits            int `json:"splits"`
		Merges            int `json:"merges"`
		SameClusters      int `json:"same_clusters"`
		NewClusters       int `json:"new_clusters"`
		NotUsedClusters   int `json:"not_used_clusters"`
		ClustersSame      int `json:"clusters_same"`
		ClustersOut       int `json:"clusters_out"`
		ClustersIn        int `json:"clusters_in"`
		FaceChangeSame    int `json:"face_change_same_clusters"`
		FaceChangePartial int `json:"face_change_partial_clusters"`
		FaceChangeExtra   int `json:"face_change_extra_clusters"`
		FaceChangeChanged int `json:"face_change_changed_clusters"`
	}
	return json.Marshal(struct {
		Runs       runPair  `json:"runs"`
		Warnings   []string `json:"compatibility_warnings"`
		Overview   overview `json:"overview"`
		Comparison struct {
			Base runComparison `json:"base"`
			Comp runComparison `json:"comp"`
		} `json:"comparison"`
		SizeDistribution struct {
			Base map[int]int `json:"base"`
			Comp map[int]int `json:"comp"`
		} `json:"size_distribution"`
		ClusterOverlaps       []ClusterOverlap       `json:"cluster_overlaps"`
		ProposedPersonChanges []ProposedPersonChange `json:"proposed_person_changes"`
		FaceMovements         []FaceMovement         `json:"face_movements"`
	}{
		Runs: runPair{Base: c.BaseRun, Comp: c.CandidateRun}, Warnings: c.Warnings,
		Overview: overview{TotalFaces: c.CommonFaces + c.FacesOnlyInBase + c.FacesOnlyInCandidate, CommonFaces: c.CommonFaces, FacesOnlyInBase: c.FacesOnlyInBase, FacesOnlyInComp: c.FacesOnlyInCandidate, UnchangedFaces: c.UnchangedFaces, MovedFaces: c.MovedFaces, NewlyClustered: c.NewlyClusteredFaces, NoLongerClustered: c.NoLongerClusteredFaces, Splits: c.Splits, Merges: c.Merges, SameClusters: c.SameClusters, NewClusters: c.NewClusters, NotUsedClusters: c.NotUsedClusters, ClustersSame: c.ClustersSame, ClustersOut: c.ClustersOut, ClustersIn: c.ClustersIn, FaceChangeSame: c.FaceChangeSame, FaceChangePartial: c.FaceChangePartial, FaceChangeExtra: c.FaceChangeExtra, FaceChangeChanged: c.FaceChangeChanged},
		Comparison: struct {
			Base runComparison `json:"base"`
			Comp runComparison `json:"comp"`
		}{Base: runComparison{Faces: c.InputFaceCounts["base"], FacesOnlyIn: c.FacesOnlyInBase, Clusters: c.BaseClusters, Singletons: c.BaseSingletons, MultiFaceClusters: c.BaseMultiFaceClusters, MixedClusters: c.BaseMixedClusters, ClusterSizeDistribution: c.BaseClusterSizeDistribution, AveragePurity: c.BaseAveragePurity, AverageConsistency: c.BaseAverageConsistency, AverageConnectivity: c.BaseAverageConnectivity, ProposedPersonClusters: c.BaseProposedPersonClusters, Assignments: c.BaseAssignmentEvents, AssignmentStats: c.BaseAssignmentStats}, Comp: runComparison{Faces: c.InputFaceCounts["candidate"], FacesOnlyIn: c.FacesOnlyInCandidate, Clusters: c.CandidateClusters, Singletons: c.CandidateSingletons, MultiFaceClusters: c.CandidateMultiFaceClusters, MixedClusters: c.CandidateMixedClusters, ClusterSizeDistribution: c.CandidateClusterSizeDistribution, AveragePurity: c.CandidateAveragePurity, AverageConsistency: c.CandidateAverageConsistency, AverageConnectivity: c.CandidateAverageConnectivity, ProposedPersonClusters: c.CandidateProposedPersonClusters, Assignments: c.CandidateAssignmentEvents, AssignmentStats: c.CandidateAssignmentStats}},
		SizeDistribution: struct {
			Base map[int]int `json:"base"`
			Comp map[int]int `json:"comp"`
		}{Base: c.BaseClusterSizeDistribution, Comp: c.CandidateClusterSizeDistribution}, ClusterOverlaps: c.ClusterOverlaps, ProposedPersonChanges: c.ProposedPersonChanges, FaceMovements: c.Movements,
	})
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
	id                                string
	faces                             map[string]struct{}
	size                              int
	mixed                             bool
	proposedPerson                    string
	proposedPersonRef                 PersonRef
	purity, consistency, connectivity float64
	people                            map[string]personFaces
}

type personFaces struct {
	ref   PersonRef
	faces map[string]struct{}
}

type faceAssignment struct {
	person PersonRef
	state  string
}

type ComparisonOptions struct {
	FullList bool
}

func CompareRuns(ctx context.Context, database *sql.DB, baseID, candidateID string) (Comparison, error) {
	return CompareRunsWithOptions(ctx, database, baseID, candidateID, ComparisonOptions{})
}

func CompareRunsWithOptions(ctx context.Context, database *sql.DB, baseID, candidateID string, options ComparisonOptions) (Comparison, error) {
	// Historical metrics intentionally read only clustering_runs, clusters,
	// memberships, and run-linked assignment events. Current assignment and
	// disposition projections are not used to retroactively rewrite a run.
	base, baseClusters, baseInput, baseAssignments, err := readComparisonRun(ctx, database, baseID)
	if err != nil {
		return Comparison{}, err
	}
	candidate, candidateClusters, candidateInput, candidateAssignments, err := readComparisonRun(ctx, database, candidateID)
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
	result.BaseAssignmentStats = assignmentStats(baseClusters, baseAssignments)
	result.CandidateAssignmentStats = assignmentStats(candidateClusters, candidateAssignments)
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
			people := comparePeople(left, right, baseSet, candidateSet)
			resultClass := classifyClusterOverlap(left, right)
			overlap := ClusterOverlap{BaseClusterKey: left.key, CompClusterKey: right.key, BaseClusterID: left.id, CompClusterID: right.id, Faces: intersection, Jaccard: float64(intersection) / float64(union), BaseFaces: left.size, CompFaces: right.size, BasePeople: len(left.people), CompPeople: len(right.people), People: people, Result: resultClass}
			if options.FullList || !sameFaceSet(left, right) {
				result.ClusterOverlaps = append(result.ClusterOverlaps, overlap)
			}
			switch resultClass {
			case "same":
				result.FaceChangeSame++
			case "partial":
				result.FaceChangePartial++
			case "extra":
				result.FaceChangeExtra++
			case "changed":
				result.FaceChangeChanged++
			}
			if left.proposedPerson != right.proposedPerson {
				result.ProposedPersonChanges = append(result.ProposedPersonChanges, ProposedPersonChange{BaseClusterKey: left.key, CompClusterKey: right.key, BaseClusterID: left.id, CompClusterID: right.id, BasePersonID: left.proposedPerson, CompPersonID: right.proposedPerson, BasePersonName: left.proposedPersonRef.Name, CompPersonName: right.proposedPersonRef.Name, Faces: intersection, People: people})
			}
		}
	}
	for _, left := range baseClusters {
		used := false
		out := false
		for _, right := range candidateClusters {
			faces := overlap(left, right, baseSet, candidateSet)
			if faces > 0 {
				used = true
				if faces < left.size {
					out = true
				}
			}
		}
		if used {
			result.SameClusters++
		}
		if out {
			result.ClustersOut++
		}
		if !used {
			result.NotUsedClusters++
		}
	}
	for _, right := range candidateClusters {
		used := false
		in := false
		for _, left := range baseClusters {
			faces := overlap(left, right, baseSet, candidateSet)
			if faces > 0 {
				used = true
				if faces < right.size {
					in = true
				}
			}
		}
		if !used {
			result.NewClusters++
		}
		if in {
			result.ClustersIn++
		}
	}
	for _, left := range baseClusters {
		for _, right := range candidateClusters {
			if overlap(left, right, baseSet, candidateSet) > 0 && sameFaceSet(left, right) {
				result.ClustersSame++
			}
		}
	}
	sort.Slice(result.ClusterOverlaps, func(i, j int) bool {
		left, right := result.ClusterOverlaps[i], result.ClusterOverlaps[j]
		if left.BaseClusterKey != right.BaseClusterKey {
			return left.BaseClusterKey < right.BaseClusterKey
		}
		if left.BaseFaces != right.BaseFaces {
			return left.BaseFaces > right.BaseFaces
		}
		if left.CompFaces != right.CompFaces {
			return left.CompFaces > right.CompFaces
		}
		if left.BasePeople != right.BasePeople {
			return left.BasePeople > right.BasePeople
		}
		if left.CompPeople != right.CompPeople {
			return left.CompPeople > right.CompPeople
		}
		return left.CompClusterKey < right.CompClusterKey
	})
	for face := range baseSet {
		if _, ok := candidateSet[face]; !ok {
			result.NoLongerClusteredFaces++
			if cluster, exists := baseByFace[face]; exists {
				result.Movements = append(result.Movements, makeMovement(face, &cluster, nil, baseAssignments, candidateAssignments, "no-longer-clustered"))
			}
			continue
		}
		left, lok := baseByFace[face]
		right, rok := candidateByFace[face]
		if !lok || !rok {
			if lok {
				result.Movements = append(result.Movements, makeMovement(face, &left, nil, baseAssignments, candidateAssignments, "no-longer-clustered"))
			}
			if rok {
				result.Movements = append(result.Movements, makeMovement(face, nil, &right, baseAssignments, candidateAssignments, "newly-clustered"))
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
		if options.FullList || class != "unchanged" {
			result.Movements = append(result.Movements, makeMovement(face, &left, &right, baseAssignments, candidateAssignments, class))
		}
	}
	for face := range candidateSet {
		if _, ok := baseSet[face]; !ok {
			result.NewlyClusteredFaces++
			if cluster, exists := candidateByFace[face]; exists {
				result.Movements = append(result.Movements, makeMovement(face, nil, &cluster, baseAssignments, candidateAssignments, "newly-clustered"))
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
	sort.Slice(result.ProposedPersonChanges, func(i, j int) bool {
		left, right := result.ProposedPersonChanges[i], result.ProposedPersonChanges[j]
		if left.BaseClusterKey != right.BaseClusterKey {
			return left.BaseClusterKey < right.BaseClusterKey
		}
		return left.CompClusterKey < right.CompClusterKey
	})
	return result, nil
}

func readComparisonRun(ctx context.Context, db *sql.DB, id string) (clusteringComparisonRun, []comparisonCluster, []string, map[string]faceAssignment, error) {
	var run clusteringComparisonRun
	var input string
	err := db.QueryRowContext(ctx, `SELECT id,status,algorithm,algorithm_version,k,similarity_threshold,neighbor_search_method,candidate_scope,input_face_set_json FROM clustering_runs WHERE id = ?`, id).Scan(&run.ID, &run.Status, &run.Algorithm, &run.AlgorithmVersion, &run.K, &run.SimilarityThreshold, &run.NeighborSearchMethod, &run.CandidateScope, &input)
	if err != nil {
		return run, nil, nil, nil, err
	}
	var inputs []string
	if err := json.Unmarshal([]byte(input), &inputs); err != nil {
		return run, nil, nil, nil, fmt.Errorf("decode input faces for run %q: %w", id, err)
	}
	rows, err := db.QueryContext(ctx, `SELECT c.id,c.cluster_key,COALESCE(c.proposed_person_id,''),c.is_mixed,COALESCE(c.purity,0),COALESCE(c.consistency,0),COALESCE(c.connectivity,0),COALESCE(cm.face_id,'') FROM clusters c LEFT JOIN cluster_memberships cm ON cm.cluster_id=c.id WHERE c.clustering_run_id=? ORDER BY c.cluster_key,cm.face_id`, id)
	if err != nil {
		return run, nil, nil, nil, err
	}
	defer rows.Close()
	var clusters []comparisonCluster
	for rows.Next() {
		var clusterID, key, proposedPerson, face string
		var mixed int
		var purity, consistency, connectivity float64
		if err := rows.Scan(&clusterID, &key, &proposedPerson, &mixed, &purity, &consistency, &connectivity, &face); err != nil {
			return run, nil, nil, nil, err
		}
		if len(clusters) == 0 || clusters[len(clusters)-1].key != key {
			clusters = append(clusters, comparisonCluster{id: clusterID, key: key, faces: map[string]struct{}{}, mixed: mixed != 0, proposedPerson: proposedPerson, purity: purity, consistency: consistency, connectivity: connectivity})
		}
		if face != "" {
			clusters[len(clusters)-1].faces[face] = struct{}{}
			clusters[len(clusters)-1].size++
		}
	}
	if err := rows.Err(); err != nil {
		return run, nil, nil, nil, err
	}
	assignments, err := loadAssignments(ctx, db, id)
	if err != nil {
		return run, nil, nil, nil, err
	}
	for index := range clusters {
		cluster := &clusters[index]
		cluster.people = make(map[string]personFaces)
		if cluster.proposedPerson != "" {
			ref, err := loadPersonRef(ctx, db, cluster.proposedPerson)
			if err != nil {
				return run, nil, nil, nil, err
			}
			faces := make(map[string]struct{}, len(cluster.faces))
			for face := range cluster.faces {
				faces[face] = struct{}{}
			}
			cluster.people[cluster.proposedPerson] = personFaces{ref: ref, faces: faces}
			cluster.proposedPersonRef = ref
		}
		for face := range cluster.faces {
			assignment, ok := assignments[face]
			if !ok || assignment.person.ID == "" {
				continue
			}
			person := cluster.people[assignment.person.ID]
			if person.faces == nil {
				person.ref = assignment.person
				person.faces = map[string]struct{}{}
			}
			person.faces[face] = struct{}{}
			cluster.people[assignment.person.ID] = person
		}
	}
	return run, clusters, inputs, assignments, nil
}

func loadAssignments(ctx context.Context, db *sql.DB, runID string) (map[string]faceAssignment, error) {
	rows, err := db.QueryContext(ctx, `SELECT ae.face_id, COALESCE(ae.person_id,''), ae.new_state, COALESCE(NULLIF(p.name,''), '') FROM assignment_events ae LEFT JOIN people p ON p.id = ae.person_id WHERE ae.clustering_run_id = ? ORDER BY ae.face_id, ae.created_at DESC, ae.id DESC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	assignments := make(map[string]faceAssignment)
	for rows.Next() {
		var faceID, personID, state, name string
		if err := rows.Scan(&faceID, &personID, &state, &name); err != nil {
			return nil, err
		}
		if _, exists := assignments[faceID]; exists {
			continue
		}
		assignments[faceID] = faceAssignment{person: PersonRef{ID: personID, Name: name}, state: state}
	}
	return assignments, rows.Err()
}

func loadPersonRef(ctx context.Context, db *sql.DB, personID string) (PersonRef, error) {
	var name string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(NULLIF(name,''), '') FROM people WHERE id = ?`, personID).Scan(&name)
	if err == sql.ErrNoRows {
		return PersonRef{ID: personID, Name: shortPersonID(personID)}, nil
	}
	if err != nil {
		return PersonRef{}, err
	}
	if name == "" {
		name = shortPersonID(personID)
	}
	return PersonRef{ID: personID, Name: name}, nil
}

func shortPersonID(id string) string {
	if len(id) > 8 {
		return id[len(id)-8:]
	}
	return id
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

func assignmentStats(clusters []comparisonCluster, assignments map[string]faceAssignment) AssignmentStats {
	var stats AssignmentStats
	for _, assignment := range assignments {
		if assignment.person.ID == "" {
			continue
		}
		stats.AssignedFaces++
		switch assignment.state {
		case "provisional":
			stats.ProvisionalFaces++
		case "assigned-system":
			stats.SystemFaces++
		case "assigned-user":
			stats.UserFaces++
		}
	}
	for _, cluster := range clusters {
		all, provisional, system, user := map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}
		for face := range cluster.faces {
			assignment, ok := assignments[face]
			if !ok || assignment.person.ID == "" {
				continue
			}
			all[assignment.person.ID] = struct{}{}
			switch assignment.state {
			case "provisional":
				provisional[assignment.person.ID] = struct{}{}
			case "assigned-system":
				system[assignment.person.ID] = struct{}{}
			case "assigned-user":
				user[assignment.person.ID] = struct{}{}
			}
		}
		if len(all) > 1 {
			stats.MultiPersonClusters++
		}
		if len(provisional) > 1 {
			stats.MultiProvisionalClusters++
		}
		if len(system) > 1 {
			stats.MultiSystemClusters++
		}
		if len(user) > 1 {
			stats.MultiUserClusters++
		}
	}
	return stats
}

func sameFaceSet(base, comp comparisonCluster) bool {
	if len(base.faces) != len(comp.faces) {
		return false
	}
	for face := range base.faces {
		if _, ok := comp.faces[face]; !ok {
			return false
		}
	}
	return true
}

func classifyClusterOverlap(base, comp comparisonCluster) string {
	if sameFaceSet(base, comp) {
		return "same"
	}
	if comp.size < base.size {
		return "partial"
	}
	if comp.size > base.size {
		return "extra"
	}
	return "changed"
}

func comparePeople(base, comp comparisonCluster, baseSet, compSet map[string]bool) PeopleCategories {
	result := PeopleCategories{}
	ids := map[string]struct{}{}
	for id := range base.people {
		ids[id] = struct{}{}
	}
	for id := range comp.people {
		ids[id] = struct{}{}
	}
	for id := range ids {
		basePerson, baseOK := base.people[id]
		compPerson, compOK := comp.people[id]
		baseFaces, compFaces := map[string]struct{}{}, map[string]struct{}{}
		if baseOK {
			for face := range basePerson.faces {
				if baseSet[face] && compSet[face] {
					baseFaces[face] = struct{}{}
				}
			}
		}
		if compOK {
			for face := range compPerson.faces {
				if baseSet[face] && compSet[face] {
					compFaces[face] = struct{}{}
				}
			}
		}
		name := ""
		if baseOK {
			name = basePerson.ref.Name
		}
		if name == "" && compOK {
			name = compPerson.ref.Name
		}
		if name == "" {
			name = shortPersonID(id)
		}
		switch {
		case baseOK && compOK && equalFaceMaps(baseFaces, compFaces):
			result.Same = append(result.Same, name)
		case baseOK && compOK && len(compFaces) < len(baseFaces):
			result.Partial = append(result.Partial, name)
		case baseOK && compOK && len(compFaces) > len(baseFaces):
			result.Extra = append(result.Extra, name)
		case baseOK && compOK:
			result.Changed = append(result.Changed, name)
		case baseOK:
			result.Base = append(result.Base, name)
		case compOK:
			result.Comp = append(result.Comp, name)
		}
	}
	sort.Strings(result.Same)
	sort.Strings(result.Partial)
	sort.Strings(result.Extra)
	sort.Strings(result.Changed)
	sort.Strings(result.Base)
	sort.Strings(result.Comp)
	return result
}

func equalFaceMaps(left, right map[string]struct{}) bool {
	if len(left) != len(right) {
		return false
	}
	for face := range left {
		if _, ok := right[face]; !ok {
			return false
		}
	}
	return true
}

func makeMovement(face string, base, comp *comparisonCluster, baseAssignments, compAssignments map[string]faceAssignment, classification string) FaceMovement {
	movement := FaceMovement{FaceID: face, Classification: classification}
	if base != nil {
		movement.SourceClusterKey, movement.SourceSize = base.key, base.size
		movement.BaseClusterID = base.id
	}
	if comp != nil {
		movement.DestinationClusterKey, movement.DestinationSize = comp.key, comp.size
		movement.CompClusterID = comp.id
	}
	if assignment, ok := baseAssignments[face]; ok && assignment.person.ID != "" {
		value := assignment.person
		movement.Person.Base = &value
	}
	if assignment, ok := compAssignments[face]; ok && assignment.person.ID != "" {
		value := assignment.person
		movement.Person.Comp = &value
	}
	return movement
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
