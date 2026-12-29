# Collection and Identity Summary Reports

## Summary

Add a current-state summary report in both CLI and authenticated web interfaces.

- CLI command: `whothatface report summary`
- Web route: `/report/summary`
- Supported CLI formats: text, JSON, Markdown, and CSV
- Default collection scope: all collections
- Collection filters: repeatable `--collection-id` and web query parameters
- Web default: totals-only, with collection sections available through controls
- CLI default: total report plus selected collection sections
- If exactly one collection is selected, omit the redundant total section.

All collection counts use distinct photo assets within each collection. Paths remain separately reported. A duplicate asset may contribute to multiple collections.

## Report data model

Create a report service/package that produces one structured report model consumed by all renderers.

The report includes:

### Scope and metadata

- Generation timestamp.
- Selected collections and names.
- Number of selected collections.
- Active pipeline and active clustering run metadata.
- Whether the report is totals-only or includes collection sections.

### Collection and ingestion coverage

For totals and each collection:

- Collection count.
- Photo paths.
- Missing paths.
- Distinct photo assets.
- Analyzed assets by analysis status.
- Photos with faces.
- Photos without faces.
- Total detected faces.
- Average faces per photo with faces.
- Face-photo percentage.
- Analysis failures and completed-with-errors counts.

### Current identity assignment

For totals and each collection:

- Faces by current assignment state:
  - `assigned-user`;
  - `assigned-system`;
  - `provisional`;
  - `unknown`;
  - `ambiguous`;
  - `unassigned`, if any.
- Faces with a current person link.
- Faces without a current person link.
- People with at least one current linked face.
- Named and unnamed linked people.
- Provisional people with linked faces.
- Provisional people without linked faces.
- People with user-assigned faces.
- People with system-assigned faces.
- People with provisional faces.
- Faces by disposition:
  - don’t-track;
  - incorrect-assignment;
  - false-detection;
  - no active disposition.

People statistics use `current_face_assignments` only. Historical assignment events are excluded from the primary counts.

### Recognition and reference effectiveness

For totals and each collection:

- Reference faces.
- People with at least one reference face.
- Average and maximum reference faces per represented person.
- Faces with recognition candidates.
- Faces without recognition candidates.
- Faces with candidates but unresolved current assignment.
- Candidate coverage percentage.
- Current top-candidate similarity and margin distributions.
- Assignment-state counts split by candidate availability.
- Current reference recommendations and people with recommendations.
- Possible-candidate targets and candidate counts where available.

These metrics should distinguish “no candidate exists” from “candidate exists but was not accepted,” since those indicate different bottlenecks.

### Clustering and review burden

Use the active clustering run only for current-state cluster metrics.

For totals and each selected collection:

- Active cluster count.
- Singleton clusters.
- Multi-face clusters.
- Mixed clusters.
- Faces in mixed clusters.
- Largest cluster.
- Average and median cluster size.
- Cluster-size percentiles or size buckets.
- Purity, consistency, and connectivity summaries.
- People whose faces occur in multiple active clusters.
- People with exactly one active cluster.
- Faces in clusters requiring review.
- Faces in clusters with no current assignment.

Collection cluster counts include clusters with at least one face associated with that collection. A cluster may therefore appear in multiple collection sections.

The totals report additionally includes:

- Distribution of active clusters by number of collections represented.
- Count and percentage of cross-collection clusters.
- Faces in cross-collection clusters.
- Cluster collection-combination counts, such as:
  - GW Stuff only;
  - OC Stuff only;
  - GW Stuff + OC Stuff;
  - Settings Dataset + another collection;
  - all selected collections.
- Cross-collection cluster counts must use distinct collection IDs per cluster.

## CLI interface

Add:

```text
whothatface report summary
```

Supported options:

```text
--collection-id ID       repeatable; restrict report scope
--collections ID,...     comma-separated collection IDs
--totals-only            omit collection sections
--collections-only       omit totals section
--format text|json|markdown|csv
```

Defaults:

- all collections;
- text format;
- total and collection sections;
- `--json` global output forces JSON output;
- `--totals-only` and `--collections-only` are mutually exclusive;
- selecting one collection suppresses the redundant total section unless explicitly overridden by a future option.

Output behavior:

- Text: readable grouped tables with percentages and denominators.
- Markdown: headings and tables suitable for documentation or issue reports.
- JSON: stable versioned structured report with typed totals, collection sections, distributions, and metadata.
- CSV: normalized rows with columns such as `scope`, `collection_id`, `section`, `metric`, `value`, `denominator`, `percentage`, and `notes`.

Invalid collection IDs must produce a clear error. Collection order is deterministic by collection name, with totals first where present.

## Web interface

Add authenticated:

```text
/report/summary
```

The page must:

- Require an authenticated account.
- Restrict all collection data to collections accessible to that account.
- Default to totals-only.
- Provide collection-selection controls.
- Allow switching between totals-only and totals-plus-collections views.
- Hide the total section when exactly one collection is selected.
- Preserve selected collections and display mode in the URL.
- Show sections in this order:
  1. scope and run metadata;
  2. collection coverage;
  3. assignments and review backlog;
  4. recognition/reference effectiveness;
  5. clustering;
  6. operational health.
- Use compact summary cards for headline counts and tables for detailed comparisons.
- Link useful counts to existing Photos, People, Clusters, Jobs, and collection pages where a safe route exists.
- Add a link from the main review dashboard and shared navigation.

The web report is read-only and does not require new permissions beyond collection view access.

## Testing

Add report-service tests using synthetic SQLite fixtures covering:

- distinct assets versus duplicate paths within one collection;
- the same asset appearing in multiple collections;
- missing paths;
- photos with and without faces;
- every assignment state;
- named, unnamed, provisional, and no-face people;
- reference faces and recommendation counts;
- faces with and without recognition candidates;
- singleton, mixed, multi-face, and cross-collection clusters;
- people represented in multiple clusters;
- exactly-one-collection scope suppressing totals;
- selected collection filtering;
- accessible versus inaccessible web collections.

Add renderer tests for:

- text output;
- JSON schema/version and representative values;
- Markdown tables;
- CSV headers and normalized rows;
- web totals-only default;
- collection expansion/filter behavior;
- permission filtering;
- links and empty states.

Run:

```sh
go test ./...
git diff --check
```

## Assumptions

- The first version is a snapshot report, not a historical time-series dashboard.
- Operational statistics include current job/scan/analysis state plus all-time counts by status.
- Cluster metrics use the active clustering run; historical runs are reported only as metadata or operational history.
- Collection-level cluster totals are intentionally non-additive when clusters span collections.
- Counts exclude missing photo paths from active photo/face attribution, while missing-path totals remain visible.
- No schema migration is required initially; the report is derived from existing tables.
