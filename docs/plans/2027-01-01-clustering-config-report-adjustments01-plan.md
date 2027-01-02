# Cluster Comparison Report Adjustments Checklist

This checklist tracks the approved changes to the cluster comparison report.
Each item should be marked complete only after implementation and focused tests
pass.

## Comparison model

- [x] Rename report-facing `candidate` labels and JSON fields to `comp`, while
  retaining `--candidate-run-id` as the existing CLI input flag.
- [x] Add overview metrics for total, common, input-only, unchanged, moved,
  newly clustered, no-longer-clustered, split, and merge faces.
- [x] Add cluster reuse metrics: same clusters, new clusters, not-used clusters,
  exact same clusters, clusters out, and clusters in.
- [x] Define same clusters as Base clusters with any overlap with Comp.
- [x] Define new clusters as Comp clusters with no Base overlap.
- [x] Define not-used clusters as Base clusters with no Comp overlap.
- [x] Define exact same clusters as overlapping pairs with identical face sets.
- [x] Define clusters out as distinct Base clusters with an overlapping Comp
  pair containing fewer shared faces than the Base cluster.
- [x] Define clusters in as distinct Comp clusters with an overlapping Base pair
  containing fewer shared faces than the Comp cluster.
- [x] Use historical run-linked `assignment_events`, deduplicated to the latest
  event per face and run, for assignment metrics.
- [x] Add assignment-state counts for provisional, system, and user
  assignments.
- [x] Add multi-person cluster counts for all assignments and each assignment
  state.
- [x] Build people sets from historical run-linked assignments plus each
  cluster’s proposed person.
- [x] Add people categories: `same`, `partial`, `extra`, `changed`, `base`, and
  `comp`.
- [x] Define `same` as identical person face sets, `partial` as fewer Comp
  faces, `extra` as more Comp faces, and `changed` as equal counts with
  different face membership.
- [x] Add Base and Comp person objects to face movement entries.

## Output formats

- [x] Support `--format text|markdown|json|csv`.
- [x] Render text output with section headers, aligned column headers,
  separator rows, and dynamically sized columns.
- [x] Render aligned Base/Comp comparison tables in text output.
- [x] Render aligned overlap, proposed-person, and face-movement tables in text
  output.
- [x] Add Markdown output using section headings and GitHub-Flavored Markdown
  tables with the same content as text output.
- [x] Keep JSON as a grouped structure containing `runs`, `overview`,
  `comparison`, `size_distribution`, `cluster_overlaps`,
  `proposed_person_changes`, and `face_movements`.
- [x] Place JSON detail sections after the grouped summary sections.
- [x] Keep the global output schema version unchanged.
- [x] Retain stable typed CSV records and update them with `comp` terminology,
  all metrics, people categories, and Base/Comp person ID/name fields.
- [x] Use semicolon-separated people values in CSV.
- [x] Use `Faces` rather than `Size` in human-readable output.
- [x] Render names when available and short IDs otherwise.
- [x] Render missing proposed people as `None` in text and Markdown.

## Detail filtering and sorting

- [x] Add `--full-list` and apply it consistently to text, Markdown, JSON, and
  CSV.
- [x] By default, omit exact-same cluster overlap pairs.
- [x] By default, omit unchanged face movements.
- [x] With `--full-list`, include all cluster overlap pairs and face movements.
- [x] Retain actual proposed-person changes in the default detailed output.
- [x] Sort cluster overlaps by Base cluster key, Base face count, Comp face
  count, Base people count, and Comp people count.

## Tests

- [x] Test cluster reuse metrics, splits, and merges.
- [x] Test assignment-state counts and multi-person cluster counts.
- [x] Test all six people categories.
- [x] Test named and unnamed people formatting.
- [x] Test Base/Comp person objects on face movements.
- [x] Test exact-same filtering and `--full-list` behavior.
- [x] Test overlap sorting.
- [x] Test aligned text table headers and separators.
- [x] Test Markdown headings and tables.
- [x] Test the grouped JSON structure and detail-field ordering.
- [x] Test complete CSV records and renamed fields.
- [x] Test all supported output formats.
- [x] Test historical run-linked assignment behavior.
- [x] Test missing, failed, queued, running, cancelled, active, and superseded
  runs.

## Verification

- [x] Run `go test ./...` successfully.
- [x] Run `git diff --check` successfully.
