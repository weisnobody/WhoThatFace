# Cluster Comparison Report Adjustments — Pass 1 Checklist

This checklist covers the approved layout, sorting, data-consistency, and
output-completeness adjustments for the cluster comparison report.

## Comparison data and JSON

- [x] Add `faces_only_in_base` and `faces_only_in_comp` to the grouped JSON
  `overview`.
- [x] Ensure grouped JSON Base and Comp comparison sections retain all current
  metrics, including averages, cluster counts, assignments, assignment-state
  counts, and multi-person counts.
- [x] Define exact-same clusters using complete Base and Comp cluster face sets,
  not only the common-input projection.
- [x] Preserve separate semantics for proposed people, people categories, and
  historical movement assignments.
- [x] Keep movement person values sourced only from historical run-linked
  assignments; do not fall back to current assignments.
- [x] Keep missing historical movement assignments as `None`.
- [x] Retain `People.base` and `People.comp`; they are not duplicates of the
  proposed-person columns.
- [x] Add regression coverage showing proposed-person and people-category
  values can differ legitimately.

## Text output

- [x] Indent every report table row, header, and separator by two spaces.
- [x] Keep dynamic column sizing, left-align text, and right-align numeric
  columns.
- [x] Render zero values in Size Distribution as blank cells.
- [x] Keep Size Distribution sorted by `Faces` ascending.
- [x] Include average purity, consistency, connectivity, assignment-state
  counts, and multi-person counts by assignment state in active text output.
- [x] Use the exact compact table headers from the approved notes:
  - Overview: `Stat`, `Amount`
  - Comparison: `Stat`, `Base`, `Comp`
  - Size Distribution: `Faces`, `Base`, `Comp`
  - Cluster overlaps: `Base Cluster`, `Comp Cluster`, `Faces`, `Jaccard`,
    `Faces`, `Comp`, `People`, `Comp`
  - Proposed-person changes: `Base Cluster`, `Comp Cluster`, `Person`, `Comp`,
    `Faces`, `Same`, `Partial`, `Extra`, `Changed`, `Base`, `Comp`
  - Face movement: `Face`, `Base Cluster`, `Comp Cluster`, `Faces`, `Comp`,
    `Class`, `Person`, `Comp`
- [x] Map the duplicate compact headers consistently:
  - Cluster overlap `Faces`, `Comp`, `People`, `Comp` mean Base Faces, Comp
    Faces, Base People, and Comp People.
  - Proposed-person `Person` and first `Comp` mean Base and Comp proposed
    people; final `Base` and `Comp` mean people categories.
  - Face movement `Person` and `Comp` mean Base and Comp historical assigned
    people.

## Markdown and CSV output

- [x] Make Markdown contain the same sections, metrics, rows, values, and
  columns as text, using GFM tables.
- [x] Apply the compact headers and numeric/value formatting to Markdown.
- [x] Render missing proposed people as `None` in Markdown.
- [x] Keep the stable 29-column CSV record structure.
- [x] Add all comparison metrics to CSV, including averages, cluster counts,
  size distributions, assignment counts, assignment-state counts, and
  multi-person counts.
- [x] Keep `comp` terminology in report-facing CSV fields and run roles.
- [x] Keep people category values semicolon-separated.
- [x] Include Base/Comp person IDs and names for movement and proposed-person
  records.
- [x] Preserve the same filtering behavior across text, Markdown, JSON, and
  CSV.

## Filtering and sorting

- [x] Keep default filtering of exact-same cluster overlaps and unchanged face
  movements.
- [x] Keep `--full-list` behavior for all output formats.
- [x] Retain actual proposed-person changes in default detailed output.
- [x] Sort Cluster overlaps by Base Cluster ascending, then Base Faces,
  Comp Faces, Base People, and Comp People in descending order.
- [x] Leave Size Distribution sorting ascending by Faces.

## Cleanup

- [x] Remove the obsolete commented-out renderer containing old
  `candidate`/`intersection`/`size` terminology.

## Tests

- [x] Test JSON overview input-only fields.
- [x] Test complete-face-set exact-same behavior when Base and Comp inputs
  differ.
- [x] Test historical-only movement person values, including `None`.
- [x] Test distinct proposed-person and people-category values.
- [x] Test two-space table indentation and numeric right alignment.
- [x] Test blank zero Size Distribution cells and ascending order.
- [x] Test descending Cluster overlap face sorting.
- [x] Test exact compact headers for all detail tables.
- [x] Test text and Markdown metric parity.
- [x] Test complete CSV summary metrics and stable row widths.
- [x] Preserve coverage for split/merge metrics, filtering, `--full-list`,
  assignment states, people categories, run statuses, and all output formats.

## Verification

- [x] Run `go test ./...` successfully.
- [x] Run `git diff --check` successfully.
