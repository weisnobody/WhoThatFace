# Configurable Clustering Algorithms and Run Comparison

## Summary

Add explicit algorithm-version selection and per-run `clustering_k` overrides while preserving immutable run metadata. Introduce a comparison command for two completed runs that reports overview-style metrics, cluster overlap, splits/merges, and per-face movement.

The current repository has only one executable strategy: mutual-kNN graph construction followed by connected components. `exact` and `ann` are neighbor-search methods, not separate algorithms. `mutual-knn-v2-anchor-safe` exists only in historical branch code and should be restored through an explicit algorithm registry.

## Key Changes

- Add global `clustering_algorithm_version` configuration.
- Add per-run CLI overrides:
  - `--algorithm-version`
  - `--clustering-k`
  - `--dry-run`
- Keep `clustering_k` independent from algorithm selection. The historical v2 use of `K=10` was a paired configuration choice, not an inherent algorithm requirement.
- Add an algorithm registry/dispatcher with explicit implementations:
  - `mutual-knn-v1`: legacy mutual-kNN connected components behavior.
  - `mutual-knn-v2-anchor-safe`: mutual-kNN connected components with edges rejected when both faces have conflicting known identities.
- Preserve `mutual-knn-v1` as a reproducible legacy behavior rather than silently applying the newer anchor guard under the old name.
- Continue recording the effective algorithm version, `k`, search method, thresholds, scope, and input face set in `clustering_runs`.
- Separate candidate computation from promotion:
  - Experimental CLI runs are dry-run candidates by default and remain `completed`.
  - They must not create provisional people, write assignment events, refresh recommendations, or become active.
  - Add `cluster run accept --run-id` to apply a completed candidate and activate it.
  - Automatic worker clustering continues using the configured global settings and the existing operational activation behavior.
- Add `cluster compare --base-run-id ID --candidate-run-id ID`.
- The comparison result will include:
  - run metadata and compatibility warnings;
  - input-face counts, common faces, faces only in either run, cluster counts, singleton/multi-face counts, mixed clusters, cluster-size distributions, and average purity/consistency/connectivity;
  - assignment/proposed-person counts where persisted;
  - unchanged, moved, newly clustered, and no-longer-clustered face counts;
  - cluster overlap pairs with intersection size, Jaccard overlap, and base/candidate sizes;
  - split and merge summaries;
  - proposed-person changes;
  - per-face movement rows containing face ID, source/destination cluster keys, source/destination sizes, and movement classification.
- Support text, JSON, and CSV output. JSON is the canonical structured format; CSV is intended for detailed external analysis.
- Compare the common face set by default while explicitly reporting input-set differences. Do not pretend runs with different inputs are directly equivalent.
- Keep comparison metrics distinct from the current-state overview report. Historical run metrics come from stored memberships and run metadata; current assignment/disposition counts are not retroactively reconstructible for old runs unless separately snapshotted.

## Tests

- Configuration tests for global algorithm-version and `clustering_k` resolution.
- CLI tests for per-run overrides, invalid algorithm versions, invalid `k`, and dry-run behavior.
- Algorithm regression tests proving v1 and v2 differ on conflicting known identities while retaining deterministic output.
- Tests that dry-run candidates do not create assignments, provisional people, recommendation updates, or active-run changes.
- Acceptance tests proving a completed candidate can be promoted exactly once and becomes active.
- Comparison tests covering:
  - identical partitions;
  - one cluster split into several;
  - several clusters merged;
  - individual face movement;
  - singleton creation/removal;
  - proposed-person changes;
  - different input face sets;
  - missing or failed runs.
- CLI rendering tests for text, JSON, and CSV comparison output.
- Update configuration, usage, SPEC, and DESIGN documentation with algorithm availability, dry-run/promotion semantics, and comparison interpretation.

## Assumptions

- Global settings control worker-triggered clustering.
- Per-run overrides are initially exposed through the CLI and clustering service request model, not the web UI.
- Initial comparison is exactly two runs; multi-run experiment grouping can be added later.
- The default configured algorithm remains `mutual-knn-v1` until the user explicitly changes it.
- The current branch’s conflicting-identity edge guard will be assigned to the explicit v2 implementation rather than remaining hidden under the v1 label.
- No new clustering family such as DBSCAN, HDBSCAN, spectral clustering, or community detection is included in the first implementation. The registry should make those possible later, but they require additional parameters, validation, and benchmarking.
