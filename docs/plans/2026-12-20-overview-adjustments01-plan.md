# Overview Report Adjustments 01

## Summary

Refine the existing overview report across the report model, CLI renderers, and web dashboard.

The report will add collection-overlap metrics and clustering histograms, improve percentage/denominator presentation, make text and Markdown output table-oriented, shorten IDs only for human-facing formats, and add command-specific help.

## Implementation Changes

### Report model and calculations

- Add `photos.multiple_collections`, counting distinct photo assets associated with more than one selected collection.
- Rename face metrics to `assigned_faces` and `unassigned_faces`.
- Count `provisional_people` as provisional people with at least one current linked face. Keep separate counts for provisional people with and without faces.
- Add percentage metadata for report rows using these denominators:
  - photo metrics: distinct photo assets;
  - face metrics: total faces;
  - people records: no percentage;
  - people-with-faces and other people metrics: people with faces;
  - cluster metrics: active clusters, or total faces for face-based metrics;
  - histogram rows: the corresponding histogram population.
- Add a histogram for people represented in multiple active clusters:
  - bucket key: number of active clusters per person;
  - value: number of people;
  - also report total faces belonging to those people;
  - omit the one-cluster bucket.
- Add histograms for:
  - multi-face clusters, keyed by the number of distinct assigned people represented in each cluster;
  - mixed clusters, using the same distinct-person definition;
  - omit the one-person bucket for these histograms.
- Add a face-count-per-cluster histogram:
  - x-axis/bucket key: faces in a cluster;
  - value: number of clusters;
  - preserve exact low-count buckets from `1` upward while the report remains compact;
  - initially preserve exact values through `9`, including isolated exact values such as `168` and `1,249`;
  - as occupied low counts grow toward `16` and the report approaches 10–15 rows, compress values starting from the high end of the exact low-count range into logarithmic ranges;
  - retain clearly isolated large values as individual outlier buckets.
- Keep histogram calculations scoped to the active clustering run and selected collections.
- Preserve full IDs in JSON and CSV. Use the existing application convention of the last eight characters for text, Markdown, and web output.

### CLI output

- Add `report -h`, `report summary -h`, and `help report` support using the existing command-help conventions.
- Reformat default text output into fixed-width, SQLite-style tables:
  - one metric per row;
  - columns for metric, value, and percentage where applicable;
  - two-space indentation inside sections;
  - blank lines between sections and larger separators between collections.
- Render collections before the total section when both are present.
- Split map-valued output into individual rows:
  - assignment states;
  - dispositions;
  - histogram buckets;
  - cross-collection cluster counts;
  - collection combinations;
  - operational status maps.
- Use human-readable shortened IDs in text output.
- Render the new histograms as tabular rows, including counts and applicable percentages.

### Markdown output

- Render each report section under a third-level heading such as `### Photos`.
- Use separate two- or three-column tables per section rather than a shared `Section` column.
- Add a percentage column to tables.
- Split map-valued metrics into separate rows.
- Place collection sections before the total section.
- Use shortened IDs in displayed Markdown values.
- Include all new histogram metrics in dedicated tables or section tables.

### Web report

- Keep `/report/summary` read-only and collection-permission filtered.
- Add the new metrics and percentage values to the report cards/tables.
- Render the clustering histograms as compact accessible bar charts with accompanying tabular values; do not add a charting dependency.
- Split map-valued metrics into individual rows instead of displaying Go map formatting.
- Use shortened IDs in human-facing labels.
- Preserve the existing totals-only default and collection expansion controls.
- Place collection sections before totals when both views are displayed.

## Testing

Add or extend tests for:

- distinct assets associated with multiple collections;
- renamed assigned/unassigned face fields;
- provisional people with and without linked faces;
- percentage denominators and blank percentages for total rows;
- people-in-multiple-clusters histogram values and face totals;
- multi-face and mixed-cluster distinct-person histograms;
- dynamic face-count cluster buckets, including exact low buckets, logarithmic compression, and isolated outliers;
- map-valued metrics rendered as separate rows;
- shortened IDs in text, Markdown, and web output while JSON/CSV retain full IDs;
- text table layout and section ordering;
- Markdown section headings and percentage columns;
- web histogram rendering and collection filtering;
- `report -h`, `report summary -h`, and `help report`.

Validation commands:

```sh
go test ./...
git diff --check
```

## Assumptions

- “Photo” means a distinct `photo_assets` record, not a photo path.
- “People in a cluster” means distinct people from current face assignments; unassigned faces do not count as people.
- Histogram bucket `1` is omitted only for the people-per-cluster, multi-face-cluster, and mixed-cluster histograms as requested; it remains valid for the faces-per-cluster histogram.
- The report schema version remains unchanged because the report has not yet been consumed externally.
- The existing global `help` command is reused rather than introducing a new help mechanism.
