# Clustering Configuration Report Pass 4 Checklist

This checklist tracks the remaining output, contract, and regression-coverage
gaps identified against `2026-12-29-clustering-config-report-plan.md`.

## Comparison output completeness

- [x] Include mixed-cluster counts and cluster-size distributions in text
  comparison output.
- [x] Include every promised comparison metric in CSV output, including
  averages, singleton/multi-face counts, mixed counts, distributions,
  assignment-event counts, and proposed-person counts.
- [x] Make CSV `run_role` values unambiguous for base, candidate, and aggregate
  comparison rows.

## Comparison and historical-state tests

- [x] Add explicit comparison tests for active and superseded runs.
- [x] Add a regression test proving current assignment/disposition changes do
  not alter historical comparison metrics.

## Documentation and worker coverage

- [x] Document the complete CSV column schema and record-type population rules.
- [x] Add a worker-triggered clustering test proving global algorithm and `k`
  settings are used independently of CLI-only overrides.

## Verification

- [x] Run `go test ./...` and `git diff --check` successfully.
