package clustering

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/weisnobody/whothatface/internal/audit"
	"github.com/weisnobody/whothatface/internal/id"
	"github.com/weisnobody/whothatface/internal/recognition"
	"github.com/weisnobody/whothatface/internal/representative"
	"github.com/weisnobody/whothatface/internal/review"
)

type Processor struct {
	db     *sql.DB
	store  RunStore
	config Config
}

// RunOptions controls a single clustering execution. Overrides are applied
// only to this run and are recorded in its immutable metadata.
type RunOptions struct {
	AlgorithmVersion string
	K                int
	KSet             bool
	DryRun           bool
}

func NewProcessor(database *sql.DB, config Config) Processor {
	return Processor{db: database, store: NewRunStore(database), config: config}
}

// Run groups all faces with embeddings. Partial clustering is intentionally
// unavailable until active-run invalidation and fixed-anchor semantics are
// implemented.
func (p Processor) Run(ctx context.Context, scope string) (string, error) {
	if scope != "" && scope != "all" {
		return "", fmt.Errorf("clustering only supports scope all until subset invalidation is implemented")
	}
	return p.run(ctx, "all", nil, RunOptions{})
}

func (p Processor) RunWithOptions(ctx context.Context, scope string, options RunOptions) (string, error) {
	if scope != "" && scope != "all" {
		return "", fmt.Errorf("clustering only supports scope all until subset invalidation is implemented")
	}
	return p.run(ctx, "all", nil, options)
}

// Accept promotes a completed dry-run candidate exactly once. It is the only
// path that turns candidate memberships into current assignments.
func (p Processor) Accept(ctx context.Context, runID string) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM clustering_runs WHERE id = ?`, runID).Scan(&status); err != nil {
		return err
	}
	if status != "completed" {
		return fmt.Errorf("clustering run %q is not a completed candidate", runID)
	}
	rows, err := tx.QueryContext(ctx, `SELECT c.id, COALESCE(c.proposed_person_id, ''), c.is_mixed, c.purity, c.connectivity, cm.face_id FROM clusters c JOIN cluster_memberships cm ON cm.cluster_id = c.id WHERE c.clustering_run_id = ? ORDER BY c.id, cm.face_id`, runID)
	if err != nil {
		return err
	}
	defer rows.Close()
	type group struct {
		id                   string
		person               string
		mixed                int
		purity, connectivity sql.NullFloat64
		faces                []string
	}
	var groups []group
	for rows.Next() {
		var clusterID, person string
		var mixed int
		var purity, connectivity sql.NullFloat64
		var faceID string
		if err := rows.Scan(&clusterID, &person, &mixed, &purity, &connectivity, &faceID); err != nil {
			return err
		}
		if len(groups) == 0 || groups[len(groups)-1].id != clusterID {
			groups = append(groups, group{id: clusterID, person: person, mixed: mixed, purity: purity, connectivity: connectivity})
		}
		current := &groups[len(groups)-1]
		current.faces = append(current.faces, faceID)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	store := review.NewStore(p.db)
	people := make(map[string]struct{})
	var auditEvents []audit.Event
	for _, cluster := range groups {
		// Mixed clusters intentionally remain review-only, matching normal
		// operational clustering behavior.
		if cluster.mixed != 0 {
			continue
		}
		personID := cluster.person
		if personID == "" {
			personID, err = findOrCreateProvisionalPersonTx(ctx, tx, cluster.faces)
			if err != nil {
				return err
			}
		}
		people[personID] = struct{}{}
		for _, faceID := range cluster.faces {
			purity, connectivity := nullableFloat64(cluster.purity), nullableFloat64(cluster.connectivity)
			state, assignedPerson, evidence, err := acceptedAssignment(ctx, tx, faceID, personID, runID, purity, connectivity, p.config.WithDefaults().RecognitionThresholds)
			if err != nil {
				return err
			}
			_, auditEvent, err := store.AssignInTx(ctx, tx, faceID, assignedPerson, state, review.Actor{Type: "system"}, evidence, "cluster-accepted")
			if err != nil {
				return err
			}
			auditEvents = append(auditEvents, auditEvent)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `UPDATE clustering_runs SET status = 'superseded', superseded_by = ? WHERE status = 'active' AND id <> ?`, runID, runID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE clustering_runs SET status = 'active', accepted_at = ? WHERE id = ? AND status = 'completed'`, now, runID); err != nil {
		return err
	}
	for _, event := range auditEvents {
		if err := audit.RecordInTx(ctx, tx, event); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	thresholds := p.config.WithDefaults().RecognitionThresholds
	recognitionProcessor := recognition.NewProcessor(p.db, thresholds)
	for personID := range people {
		if _, err := representative.NewStore(p.db).Ensure(ctx, personID); err != nil && !errors.Is(err, representative.ErrNoUsableFace) {
			return err
		}
		if err := recognitionProcessor.RefreshRecommendations(ctx, personID); err != nil {
			return err
		}
	}
	return nil
}

func acceptedAssignment(ctx context.Context, tx *sql.Tx, faceID, proposedPerson, runID string, purity, connectivity *float32, thresholds recognition.Thresholds) (review.AssignmentState, string, review.Evidence, error) {
	var candidatePerson string
	var candidate recognition.Candidate
	err := tx.QueryRowContext(ctx, `SELECT person_id, similarity, margin, support_count, quality, detection_confidence FROM recognition_candidates WHERE face_id = ? ORDER BY created_at DESC, rank LIMIT 1`, faceID).Scan(&candidatePerson, &candidate.Similarity, &candidate.Margin, &candidate.Support, &candidate.Quality, &candidate.Detection)
	state := review.Provisional
	agreement := false
	var agreementValue *bool
	purityValue, connectivityValue := float32(0), float32(0)
	if purity != nil {
		purityValue = *purity
	}
	if connectivity != nil {
		connectivityValue = *connectivity
	}
	if err == nil {
		agreement = candidatePerson == proposedPerson
		agreementValue = &agreement
		candidate.PersonID = candidatePerson
		candidate.Purity, candidate.Connectivity, candidate.References, candidate.Agreement = purityValue, connectivityValue, true, agreement
		level := recognition.Classify(candidate, thresholds)
		if level == recognition.EvidenceHigh && agreement {
			state = review.AssignedSystem
		}
		if level == recognition.EvidenceManual && agreement {
			state = review.Unknown
		}
	} else if err != sql.ErrNoRows {
		return "", "", review.Evidence{}, err
	}
	assignedPerson := proposedPerson
	if state == review.Unknown {
		assignedPerson = ""
	}
	return state, assignedPerson, review.Evidence{ClusteringRunID: runID, Similarity: &candidate.Similarity, Margin: &candidate.Margin, Support: &candidate.Support, Quality: &candidate.Quality, Detection: &candidate.Detection, Purity: purity, Connectivity: connectivity, Agreement: agreementValue}, nil
}

func findOrCreateProvisionalPersonTx(ctx context.Context, tx *sql.Tx, faceIDs []string) (string, error) {
	for _, faceID := range faceIDs {
		var personID string
		err := tx.QueryRowContext(ctx, `SELECT c.proposed_person_id FROM cluster_memberships cm JOIN clusters c ON c.id = cm.cluster_id JOIN clustering_runs r ON r.id = c.clustering_run_id JOIN people p ON p.id = c.proposed_person_id WHERE cm.face_id = ? AND r.status = 'active' AND p.is_provisional = 1 ORDER BY r.accepted_at DESC LIMIT 1`, faceID).Scan(&personID)
		if err == nil && personID != "" {
			return personID, nil
		}
		if err != sql.ErrNoRows {
			return "", err
		}
	}
	personID, err := id.NewUUIDv7()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = tx.ExecContext(ctx, `INSERT INTO people (id, name, is_provisional, dont_track, created_at, updated_at) VALUES (?, NULL, 1, 0, ?, ?)`, personID, now, now)
	return personID, err
}

func nullableFloat64(value sql.NullFloat64) *float32 {
	if !value.Valid {
		return nil
	}
	converted := float32(value.Float64)
	return &converted
}

func (p Processor) RunFaces(ctx context.Context, faceIDs []string) (string, error) {
	return "", fmt.Errorf("subset clustering is not available until active-run invalidation is implemented")
}

func (p Processor) run(ctx context.Context, scope string, faceIDs []string, options RunOptions) (string, error) {
	if scope == "" {
		scope = "all"
	}
	// User-confirmed faces participate as fixed identity anchors. They are
	// skipped later when assignments are applied, so clustering cannot change
	// them, but excluding them here would make newly reviewed faces lose the
	// person identity that should anchor their surrounding group.
	query := `SELECT f.id, f.embedding, f.embedding_dimension, COALESCE(ca.person_id, '') FROM faces f LEFT JOIN current_face_assignments ca ON ca.face_id = f.id WHERE f.embedding IS NOT NULL`
	queryArgs := []any{}
	if len(faceIDs) > 0 {
		placeholders := make([]string, len(faceIDs))
		for index, faceID := range faceIDs {
			placeholders[index] = "?"
			queryArgs = append(queryArgs, faceID)
		}
		query += ` AND f.id IN (` + strings.Join(placeholders, ",") + `)`
	}
	if scope == "unresolved-only" {
		query += ` AND COALESCE(ca.state, 'unassigned') NOT IN ('assigned-system', 'assigned-user')`
	}
	rows, err := p.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var faces []Face
	for rows.Next() {
		var face Face
		var blob []byte
		var dimension int
		if err := rows.Scan(&face.ID, &blob, &dimension, &face.PersonID); err != nil {
			return "", err
		}
		face.Embedding, err = decode(blob, dimension)
		if err != nil {
			return "", fmt.Errorf("face %s: %w", face.ID, err)
		}
		faces = append(faces, face)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	inputFaceIDs := make([]string, 0, len(faces))
	for _, face := range faces {
		inputFaceIDs = append(inputFaceIDs, face.ID)
	}
	runConfig := p.config.WithDefaults()
	if options.AlgorithmVersion != "" {
		runConfig.AlgorithmVersion = options.AlgorithmVersion
	}
	if options.KSet || options.K != 0 {
		runConfig.K = options.K
	}
	if runConfig.K <= 0 {
		return "", fmt.Errorf("k must be positive")
	}
	runID, err := p.store.CreateRun(ctx, runConfig, scope, inputFaceIDs)
	if err != nil {
		return "", err
	}
	result, err := GroupContext(ctx, faces, runConfig)
	if err != nil {
		return "", err
	}
	for index := range result.Clusters {
		cluster := &result.Clusters[index]
		personIDs := map[string]struct{}{}
		for _, faceID := range cluster.FaceIDs {
			for _, face := range faces {
				if face.ID == faceID && face.PersonID != "" {
					personIDs[face.PersonID] = struct{}{}
				}
			}
		}
		if len(personIDs) == 1 {
			for personID := range personIDs {
				cluster.ProposedPersonID = personID
			}
		} else if len(personIDs) == 0 && !cluster.Mixed && !options.DryRun {
			personID, createErr := findOrCreateProvisionalPerson(ctx, p.db, cluster.FaceIDs)
			if createErr != nil {
				return "", createErr
			}
			cluster.ProposedPersonID = personID
		}
	}
	// A recognition candidate that disagrees with the cluster proposal is
	// evidence for review. Determine this before persisting the result so the
	// cluster is created with the correct review status.
	for index := range result.Clusters {
		cluster := &result.Clusters[index]
		if cluster.ProposedPersonID == "" || cluster.Mixed {
			continue
		}
		for _, faceID := range cluster.FaceIDs {
			var candidatePerson string
			err := p.db.QueryRowContext(ctx, `SELECT person_id FROM recognition_candidates WHERE face_id = ? ORDER BY created_at DESC, rank LIMIT 1`, faceID).Scan(&candidatePerson)
			if err == nil && candidatePerson != cluster.ProposedPersonID {
				cluster.NeedsReview = true
				break
			}
			if err != nil && err != sql.ErrNoRows {
				return "", err
			}
		}
	}
	if err := p.store.PersistResult(ctx, runID, result); err != nil {
		return "", err
	}
	if options.DryRun {
		return runID, nil
	}
	for _, cluster := range result.Clusters {
		if cluster.ProposedPersonID == "" || cluster.Mixed {
			continue
		}
		for _, faceID := range cluster.FaceIDs {
			current, currentErr := review.NewStore(p.db).Current(ctx, faceID)
			if currentErr == sql.ErrNoRows {
				if err := review.NewStore(p.db).InitializeFace(ctx, faceID, review.Actor{Type: "system"}); err != nil {
					return "", err
				}
				current, currentErr = review.NewStore(p.db).Current(ctx, faceID)
			}
			if currentErr != nil || current.State == review.AssignedUser {
				continue
			}
			purity, connectivity := cluster.Purity, cluster.Connectivity
			var candidatePerson string
			var candidate recognition.Candidate
			agreementValue := false
			candidateErr := p.db.QueryRowContext(ctx, `SELECT person_id, similarity, margin, support_count, quality, detection_confidence FROM recognition_candidates WHERE face_id = ? ORDER BY created_at DESC, rank LIMIT 1`, faceID).Scan(&candidatePerson, &candidate.Similarity, &candidate.Margin, &candidate.Support, &candidate.Quality, &candidate.Detection)
			var agreement *bool
			state := review.Provisional
			if candidateErr == nil {
				agreementValue = candidatePerson == cluster.ProposedPersonID
				agreement = &agreementValue
				candidate.PersonID, candidate.Purity, candidate.Connectivity, candidate.References, candidate.Agreement = candidatePerson, cluster.Purity, cluster.Connectivity, true, agreementValue
				thresholds := p.config.RecognitionThresholds
				if thresholds == (recognition.Thresholds{}) {
					thresholds = recognition.DefaultThresholds()
				}
				level := recognition.Classify(candidate, thresholds)
				if level == recognition.EvidenceHigh && agreementValue {
					state = review.AssignedSystem
				}
				if level == recognition.EvidenceManual && agreementValue {
					state = review.Unknown
				}
			}
			if state == review.Unknown {
				candidatePerson = ""
			}
			personID := candidatePersonOr(cluster.ProposedPersonID, state)
			if _, err := review.NewStore(p.db).Assign(ctx, faceID, personID, state, review.Actor{Type: "system"}, review.Evidence{ClusteringRunID: runID, Similarity: &candidate.Similarity, Margin: &candidate.Margin, Support: &candidate.Support, Quality: &candidate.Quality, Detection: &candidate.Detection, Purity: &purity, Connectivity: &connectivity, Agreement: agreement}, "cluster-provisional"); err != nil {
				return "", err
			}
			if personID != "" {
				if _, err := representative.NewStore(p.db).Ensure(ctx, personID); err != nil && !errors.Is(err, representative.ErrNoUsableFace) {
					return "", err
				}
			}
		}
	}
	if err := p.store.Activate(ctx, runID); err != nil {
		return "", err
	}
	people := make(map[string]struct{})
	for _, cluster := range result.Clusters {
		if cluster.ProposedPersonID != "" {
			people[cluster.ProposedPersonID] = struct{}{}
		}
	}
	thresholds := p.config.RecognitionThresholds
	if thresholds == (recognition.Thresholds{}) {
		thresholds = recognition.DefaultThresholds()
	}
	recognitionProcessor := recognition.NewProcessor(p.db, thresholds)
	for personID := range people {
		if err := recognitionProcessor.RefreshRecommendations(ctx, personID); err != nil {
			return "", err
		}
	}
	return runID, nil
}

func candidatePersonOr(personID string, state review.AssignmentState) string {
	if state == review.Unknown {
		return ""
	}
	return personID
}

func findOrCreateProvisionalPerson(ctx context.Context, database *sql.DB, faceIDs []string) (string, error) {
	for _, faceID := range faceIDs {
		var personID string
		err := database.QueryRowContext(ctx, `
			SELECT c.proposed_person_id
			FROM cluster_memberships cm JOIN clusters c ON c.id = cm.cluster_id
			JOIN clustering_runs r ON r.id = c.clustering_run_id
			JOIN people p ON p.id = c.proposed_person_id
			WHERE cm.face_id = ? AND r.status = 'active' AND p.is_provisional = 1
			ORDER BY r.accepted_at DESC LIMIT 1`, faceID).Scan(&personID)
		if err == nil && personID != "" {
			return personID, nil
		}
		if err != sql.ErrNoRows {
			return "", err
		}
	}
	personID, err := id.NewUUIDv7()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = database.ExecContext(ctx, `INSERT INTO people (id, name, is_provisional, dont_track, created_at, updated_at) VALUES (?, NULL, 1, 0, ?, ?)`, personID, now, now)
	return personID, err
}

func decode(blob []byte, dimension int) ([]float32, error) {
	if dimension <= 0 || len(blob) != dimension*4 {
		return nil, fmt.Errorf("invalid embedding dimension or size")
	}
	values := make([]float32, dimension)
	for index := range values {
		values[index] = math.Float32frombits(binary.LittleEndian.Uint32(blob[index*4:]))
	}
	return values, nil
}
