# Cluster Comparison Report Adjustments Checklist

This checklist tracks the approved changes to the cluster comparison report.
Each item should be marked complete only after implementation and focused tests
pass.

## Comparison model

- [ ] Rename report-facing `candidate` labels and JSON fields to `comp`, while
  retaining `--candidate-run-id` as the existing CLI input flag.
- [ ] Add overview metrics for total, common, input-only, unchanged, moved,
  newly clustered, no-longer-clustered, split, and merge faces.
- [ ] Add cluster reuse metrics: same clusters, new clusters, not-used clusters,
  exact same clusters, clusters out, and clusters in.
- [ ] Define same clusters as Base clusters with any overlap with Comp.
- [ ] Define new clusters as Comp clusters with no Base overlap.
- [ ] Define not-used clusters as Base clusters with no Comp overlap.
- [ ] Define exact same clusters as overlapping pairs with identical face sets.
- [ ] Define clusters out as distinct Base clusters with an overlapping Comp
  pair containing fewer shared faces than the Base cluster.
- [ ] Define clusters in as distinct Comp clusters with an overlapping Base pair
  containing fewer shared faces than the Comp cluster.
- [ ] Use historical run-linked `assignment_events`, deduplicated to the latest
  event per face and run, for assignment metrics.
- [ ] Add assignment-state counts for provisional, system, and user
  assignments.
- [ ] Add multi-person cluster counts for all assignments and each assignment
  state.
- [ ] Build people sets from historical run-linked assignments plus each
  cluster’s proposed person.
- [ ] Add people categories: `same`, `partial`, `extra`, `changed`, `base`, and
  `comp`.
- [ ] Define `same` as identical person face sets, `partial` as fewer Comp
  faces, `extra` as more Comp faces, and `changed` as equal counts with
  different face membership.
- [ ] Add Base and Comp person objects to face movement entries.

## Output formats

- [ ] Support `--format text|markdown|json|csv`.
- [ ] Render text output with section headers, aligned column headers,
  separator rows, and dynamically sized columns.
- [ ] Render aligned Base/Comp comparison tables in text output.
- [ ] Render aligned overlap, proposed-person, and face-movement tables in text
  output.
- [ ] Add Markdown output using section headings and GitHub-Flavored Markdown
  tables with the same content as text output.
- [ ] Keep JSON as a grouped structure containing `runs`, `overview`,
  `comparison`, `size_distribution`, `cluster_overlaps`,
  `proposed_person_changes`, and `face_movements`.
- [ ] Place JSON detail sections after the grouped summary sections.
- [ ] Keep the global output schema version unchanged.
- [ ] Retain stable typed CSV records and update them with `comp` terminology,
  all metrics, people categories, and Base/Comp person ID/name fields.
- [ ] Use semicolon-separated people values in CSV.
- [ ] Use `Faces` rather than `Size` in human-readable output.
- [ ] Render names when available and short IDs otherwise.
- [ ] Render missing proposed people as `None` in text and Markdown.

## Detail filtering and sorting

- [ ] Add `--full-list` and apply it consistently to text, Markdown, JSON, and
  CSV.
- [ ] By default, omit exact-same cluster overlap pairs.
- [ ] By default, omit unchanged face movements.
- [ ] With `--full-list`, include all cluster overlap pairs and face movements.
- [ ] Retain actual proposed-person changes in the default detailed output.
- [ ] Sort cluster overlaps by Base cluster key, Base face count, Comp face
  count, Base people count, and Comp people count.

## Tests

- [ ] Test cluster reuse metrics, splits, and merges.
- [ ] Test assignment-state counts and multi-person cluster counts.
- [ ] Test all six people categories.
- [ ] Test named and unnamed people formatting.
- [ ] Test Base/Comp person objects on face movements.
- [ ] Test exact-same filtering and `--full-list` behavior.
- [ ] Test overlap sorting.
- [ ] Test aligned text table headers and separators.
- [ ] Test Markdown headings and tables.
- [ ] Test the grouped JSON structure and detail-field ordering.
- [ ] Test complete CSV records and renamed fields.
- [ ] Test all supported output formats.
- [ ] Test historical run-linked assignment behavior.
- [ ] Test missing, failed, queued, running, cancelled, active, and superseded
  runs.

## Verification

- [ ] Run `go test ./...` successfully.
- [ ] Run `git diff --check` successfully.
