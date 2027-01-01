# Clustering Configuration and Run Comparison Pass 2 Checklist

This checklist tracks the remaining work identified while reviewing
`2026-12-29-clustering-config-report-plan.md`. An item is checked only after
the implementation and its relevant tests are complete.

## Configuration and algorithm dispatch

- [x] Centralize clustering defaults in `Config.WithDefaults()` and remove
  duplicated algorithm-version fallback logic.
- [x] Ensure empty configuration resolves consistently to the configured
  default algorithm, `k`, search method, scope, and thresholds.
- [x] Replace the inline algorithm conditional with an explicit algorithm
  registry/dispatcher.
- [x] Preserve deterministic legacy v1 behavior and explicit v2 anchor-safe
  behavior through the registry.
- [x] Reject an explicitly supplied invalid `--clustering-k 0` while still
  allowing an omitted override to use the configured value.

## Candidate execution and acceptance

- [x] Make experimental CLI clustering runs dry-run candidates by default, with
  explicit operational behavior remaining available for worker-triggered runs.
- [x] Ensure dry-run candidates create no assignments, provisional people,
  recommendation updates, representatives, or active-run changes.
- [x] Make candidate acceptance transactionally atomic.
- [x] Make acceptance apply the same assignment evidence, representative, and
  recommendation behavior as normal operational promotion.
- [x] Define and test mixed-cluster behavior during acceptance.
- [x] Ensure completed candidates can be accepted exactly once, including
  repeated and concurrent acceptance attempts.

## Run comparison

- [x] Add assignment and proposed-person counts where persisted.
- [x] Add proposed-person changes between runs.
- [x] Emit per-face movement rows for newly clustered and no-longer-clustered
  faces, not only faces present in both partitions.
- [x] Add explicit movement classifications for all input-set and cluster-state
  transitions.
- [x] Expand compatibility warnings to identify differing configuration fields,
  input sets, scopes, and non-completed statuses.
- [x] Define structured behavior for missing, failed, queued, and incomplete
  runs.
- [x] Keep historical comparison metrics based on stored run data and separate
  from current-state overview metrics.

## Tests

- [x] Add configuration tests for algorithm-version and `clustering_k`
  resolution, including empty and invalid values.
- [x] Add CLI tests for overrides, invalid algorithm versions, invalid `k`, and
  default dry-run behavior.
- [x] Add algorithm registry tests for deterministic v1/v2 output.
- [x] Add dry-run side-effect tests covering assignments, provisional people,
  recommendations, representatives, and active runs.
- [x] Add acceptance tests for promotion, rollback, idempotency, and concurrent
  acceptance.
- [x] Add comparison tests for identical partitions, splits, merges, face
  movement, singleton changes, proposed-person changes, input differences, and
  missing/failed runs.
- [x] Add CLI rendering tests for text, JSON, and CSV comparison output.

## Documentation

- [x] Update configuration, usage, SPEC, and DESIGN documentation for the
  finalized dry-run default, acceptance semantics, registry behavior, and
  comparison output.
