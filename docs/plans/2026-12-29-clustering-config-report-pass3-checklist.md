# Clustering Configuration Report Pass 3 Checklist

This checklist tracks the remaining output-contract and regression-test work
from `2026-12-29-clustering-config-report-plan.md`. Items are checked only
after implementation and focused tests pass.

## Comparison output

- [x] Expand text comparison output with metadata, warnings, overview metrics,
  overlaps, proposed-person changes, and detailed movement rows.
- [x] Define CSV as a stable single-table format with a `record_type`
  discriminator for summary, warning, overlap, proposed-person, and movement
  rows.
- [x] Keep JSON as the canonical structured comparison format without breaking
  existing JSON field names.

## CLI and algorithm regression coverage

- [x] Test successful CLI algorithm-version and `clustering_k` overrides in
  persisted run metadata.
- [x] Test repeated v1 and v2 execution for deterministic ordered clusters and
  edges.
- [x] Strengthen text, JSON, and CSV rendering tests to assert required content,
  not merely non-empty output.

## Run-status and historical comparison behavior

- [x] Return a command error for missing comparison runs.
- [x] Return comparison data with explicit warnings for failed, queued,
  running, and cancelled runs.
- [x] Keep completed, active, and superseded runs comparable.
- [x] Explicitly warn on input-set differences and calculate partition metrics
  over common faces.
- [x] Keep historical metrics sourced from stored run metadata, memberships,
  cluster metrics, and run-linked assignment events only.

## Verification and documentation

- [x] Update usage/SPEC/DESIGN documentation for the finalized text and CSV
  output contracts and run-status behavior.
- [x] Run `go test ./...` and `git diff --check` successfully.
