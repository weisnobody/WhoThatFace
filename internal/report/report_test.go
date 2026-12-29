package report

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/weisnobody/whothatface/internal/db"
)

func TestBuildUsesDistinctAssetsPerCollectionAndReportsCrossCollectionClusters(t *testing.T) {
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "report.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	ctx := context.Background()
	if _, err := database.Exec(`
		INSERT INTO collections (id,name,root_path,created_at,updated_at) VALUES
		('collection-a','A','/a',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
		('collection-b','B','/b',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);
		INSERT INTO pipelines (id,model_family,model_version,model_checksums_json,detector_config_json,preprocessing_config_json,embedding_dimension,embedding_dtype,normalization,execution_provider,dependency_versions_json,created_at)
		VALUES ('pipeline','test','1','{}','{}','{}',2,'float32','l2','cpu','{}',CURRENT_TIMESTAMP);
		INSERT INTO photo_assets (id,content_sha256,byte_size,media_kind,created_at,updated_at) VALUES
		('asset-1','hash-1',1,'still',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
		('asset-2','hash-2',1,'still',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);
		INSERT INTO photo_paths (id,collection_id,asset_id,relative_path,first_seen_at,last_seen_at,file_size,media_kind) VALUES
		('path-a-1','collection-a','asset-1','one.jpg',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,1,'still'),
		('path-a-2','collection-a','asset-1','duplicate.jpg',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,1,'still'),
		('path-b-1','collection-b','asset-1','one.jpg',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,1,'still'),
		('path-b-2','collection-b','asset-2','two.jpg',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,1,'still');
		INSERT INTO analyses (id,asset_id,pipeline_id,status,created_at) VALUES
		('analysis-1','asset-1','pipeline','completed',CURRENT_TIMESTAMP),
		('analysis-2','asset-2','pipeline','completed',CURRENT_TIMESTAMP);
		INSERT INTO faces (id,analysis_id,face_index,box_left,box_top,box_right,box_bottom,created_at) VALUES
		('face-1','analysis-1',0,0,0,1,1,CURRENT_TIMESTAMP),
		('face-2','analysis-2',0,0,0,1,1,CURRENT_TIMESTAMP);
		INSERT INTO people (id,name,is_provisional,created_at,updated_at) VALUES
		('person-1','Alice',0,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);
		INSERT INTO assignment_events (id,face_id,person_id,new_state,actor_type,action,created_at) VALUES
		('event-1','face-1','person-1','assigned-user','user','test',CURRENT_TIMESTAMP);
		INSERT INTO current_face_assignments (face_id,person_id,state,event_id,updated_at) VALUES
		('face-1','person-1','assigned-user','event-1',CURRENT_TIMESTAMP);
		INSERT INTO clustering_runs (id,algorithm,algorithm_version,k,similarity_threshold,neighbor_search_method,mutual_edge_policy,candidate_scope,input_face_set_json,status,accepted_at,created_at)
		VALUES ('run','mutual-knn','test-v1',10,.45,'exact','mutual-top-k','all','[]','active',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);
		INSERT INTO clusters (id,clustering_run_id,cluster_key,is_mixed,review_status,created_at) VALUES
		('cluster','run','face-1',0,'needs-review',CURRENT_TIMESTAMP);
		INSERT INTO cluster_memberships (cluster_id,face_id) VALUES ('cluster','face-1'),('cluster','face-2');`); err != nil {
		t.Fatal(err)
	}

	result, err := Build(ctx, database, Options{IncludeTotals: true, IncludeSections: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Totals == nil || result.Totals.Photos.PhotoAssets != 2 || result.Totals.Photos.Faces != 2 {
		t.Fatalf("totals = %+v", result.Totals)
	}
	if result.Totals.Photos.MultipleCollections != 1 {
		t.Fatalf("multiple collection assets = %d, want 1", result.Totals.Photos.MultipleCollections)
	}
	if result.Totals.Faces.AssignedFaces != 1 || result.Totals.Faces.UnassignedFaces != 1 {
		t.Fatalf("assignment counts = %+v", result.Totals.Faces)
	}
	if len(result.Collections) != 2 {
		t.Fatalf("collections = %d, want 2", len(result.Collections))
	}
	for _, collection := range result.Collections {
		if collection.Collection.ID == "collection-a" && collection.Scope.Photos.PhotoAssets != 1 {
			t.Fatalf("collection A assets = %d, want 1", collection.Scope.Photos.PhotoAssets)
		}
	}
	if result.CrossCollection.CrossCollectionClusters != 1 {
		t.Fatalf("cross collection clusters = %d, want 1", result.CrossCollection.CrossCollectionClusters)
	}
	if result.Totals.Clustering.FacesInReviewClusters != 2 {
		t.Fatalf("review faces = %d, want 2", result.Totals.Clustering.FacesInReviewClusters)
	}
	if len(result.Totals.Clustering.FacesPerCluster) != 1 || result.Totals.Clustering.FacesPerCluster[0].Label != "2" {
		t.Fatalf("face cluster histogram = %+v", result.Totals.Clustering.FacesPerCluster)
	}
}

func TestBuildSuppressesTotalsForOneCollection(t *testing.T) {
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "single-report.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.Exec(`INSERT INTO collections (id,name,root_path,created_at,updated_at) VALUES ('collection-1','Photos','/photos',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	result, err := Build(context.Background(), database, Options{CollectionIDs: []string{"collection-1"}, IncludeTotals: true, IncludeSections: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Totals != nil || len(result.Collections) != 1 {
		t.Fatalf("single collection report = %+v", result)
	}
}
