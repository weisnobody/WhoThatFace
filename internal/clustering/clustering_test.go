package clustering

import (
	"reflect"
	"testing"
)

func TestGroupBuildsMutualKNNComponents(t *testing.T) {
	faces := []Face{
		{ID: "a", Embedding: []float32{1, 0}, PersonID: "alice"},
		{ID: "b", Embedding: []float32{0.99, 0.1}, PersonID: "alice"},
		{ID: "c", Embedding: []float32{0, 1}, PersonID: "bob"},
	}
	result, err := Group(faces, Config{K: 1, SimilarityThreshold: 0.9})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Clusters) != 2 || len(result.Edges) != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Clusters[0].FaceIDs) != 2 {
		t.Errorf("first cluster = %+v", result.Clusters[0])
	}
	if result.Clusters[0].Purity != 1 {
		t.Errorf("purity = %v", result.Clusters[0].Purity)
	}
	if result.Clusters[0].Consistency < 0.99 {
		t.Errorf("consistency = %v, want at least 0.99", result.Clusters[0].Consistency)
	}
}

func TestGroupReportsMixedCluster(t *testing.T) {
	faces := []Face{
		{ID: "a", Embedding: []float32{1, 0}, PersonID: "alice"},
		{ID: "b", Embedding: []float32{0.99, 0.1}, PersonID: "bob"},
	}
	result, err := Group(faces, Config{K: 1, SimilarityThreshold: 0.9, AlgorithmVersion: AlgorithmMutualKNNV2AnchorSafe})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Clusters) != 2 {
		t.Fatalf("clusters = %+v, want conflicting known identities split", result.Clusters)
	}
	for _, cluster := range result.Clusters {
		if cluster.Mixed {
			t.Fatalf("cluster = %+v, want no mixed known-identity cluster", cluster)
		}
	}
	if result.Clusters[0].Purity != 1 || result.Clusters[1].Purity != 1 {
		t.Errorf("cluster = %+v", result.Clusters[0])
	}
}

func TestAlgorithmVersionsKeepLegacyAndAnchorSafeBehaviorDistinct(t *testing.T) {
	faces := []Face{
		{ID: "a", Embedding: []float32{1, 0}, PersonID: "alice"},
		{ID: "b", Embedding: []float32{.99, .1}, PersonID: "bob"},
	}
	legacy, err := Group(faces, Config{K: 1, SimilarityThreshold: .9, AlgorithmVersion: AlgorithmMutualKNNV1})
	if err != nil {
		t.Fatal(err)
	}
	if len(legacy.Clusters) != 1 || !legacy.Clusters[0].Mixed {
		t.Fatalf("v1 = %+v, want legacy mixed cluster", legacy.Clusters)
	}
	guarded, err := Group(faces, Config{K: 1, SimilarityThreshold: .9, AlgorithmVersion: AlgorithmMutualKNNV2AnchorSafe})
	if err != nil {
		t.Fatal(err)
	}
	if len(guarded.Clusters) != 2 {
		t.Fatalf("v2 = %+v, want conflicting anchors separated", guarded.Clusters)
	}
}

func TestAlgorithmVersionsAreDeterministic(t *testing.T) {
	faces := []Face{
		{ID: "a", Embedding: []float32{1, 0}, PersonID: "alice"},
		{ID: "b", Embedding: []float32{.99, .1}, PersonID: "alice"},
		{ID: "c", Embedding: []float32{0, 1}, PersonID: "bob"},
	}
	for _, version := range AlgorithmVersions() {
		first, err := Group(faces, Config{K: 2, SimilarityThreshold: .1, AlgorithmVersion: version})
		if err != nil {
			t.Fatal(err)
		}
		second, err := Group(faces, Config{K: 2, SimilarityThreshold: .1, AlgorithmVersion: version})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("%s output is not deterministic: %#v != %#v", version, first, second)
		}
	}
}

func TestGroupAllowsUnknownFaceToConnectToKnownFace(t *testing.T) {
	result, err := Group([]Face{
		{ID: "known", Embedding: []float32{1, 0}, PersonID: "alice"},
		{ID: "unknown", Embedding: []float32{.99, .1}},
	}, Config{K: 1, SimilarityThreshold: .9})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Clusters) != 1 || len(result.Clusters[0].FaceIDs) != 2 {
		t.Fatalf("result = %+v, want known and unknown faces grouped", result)
	}
}

func TestGroupAcceptsANNSearchMethod(t *testing.T) {
	result, err := Group([]Face{
		{ID: "a", Embedding: []float32{1, 0}},
		{ID: "b", Embedding: []float32{.99, .1}},
	}, Config{K: 1, SimilarityThreshold: .9, NeighborSearchMethod: "ann"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Edges) != 1 {
		t.Fatalf("ANN edges = %d, want 1", len(result.Edges))
	}
}

func TestBenchmarkMetricsIgnoreUnknownPurityAndNormalizeConnectivity(t *testing.T) {
	if got := CalculatePurity([]string{"alice", "alice", "bob", ""}); got != float32(2)/3 {
		t.Fatalf("purity = %v, want %v", got, float32(2)/3)
	}
	if got := CalculatePurity([]string{"", ""}); got != 0 {
		t.Fatalf("unknown-only purity = %v, want 0", got)
	}
	if got := CalculateConnectivity(3, 2); got != 1 {
		t.Fatalf("connectivity = %v, want 1", got)
	}
	if got := CalculateConnectivity(3, 1); got != .5 {
		t.Fatalf("partial connectivity = %v, want .5", got)
	}
	if got := CalculateConsistency([]string{"a", "b"}, []Edge{{LeftID: "a", RightID: "b", Similarity: .8}}); got != .8 {
		t.Fatalf("consistency = %v, want .8", got)
	}
}
