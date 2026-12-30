# Clustering Algorithm and Dependency Options

## Summary

The production clustering implementation currently uses a mutual-kNN graph and
connected components. The main alternatives considered here are DBSCAN,
HDBSCAN, and spectral clustering.

Adding any of these algorithms would require more than a new grouping function.
Each has different parameters, output semantics, performance characteristics,
and evidence that must be represented in immutable clustering runs.

The recommended path is to evaluate DBSCAN and HDBSCAN in a separate Python
experiment first, compare their results with mutual-kNN, and only then decide
which implementation belongs in the production path. DBSCAN is small enough to
implement natively in Go if that keeps the production service simpler. HDBSCAN
should initially remain in Python unless avoiding a process boundary becomes a
firm requirement.

## Current architecture and shared requirements

The current implementation is in Go. It calculates cosine similarities, builds
mutual-kNN edges, forms connected components, and persists cluster memberships
and cluster-level purity, consistency, connectivity, mixed status, and review
state.

`exact` and `ann` are neighbor-search methods, not separate clustering
algorithms. The planned algorithm registry should dispatch named versions such
as `mutual-knn-v1` and `mutual-knn-v2-anchor-safe` while preserving the
effective algorithm and parameters in each `clustering_runs` record.

An algorithm interface would need to support:

- deterministic output;
- context cancellation;
- validation of algorithm-specific settings;
- face IDs and embeddings as input;
- cluster memberships and useful evidence as output;
- compatibility with existing review and comparison reports.

The current system assumes every input face appears in exactly one cluster,
including an isolated singleton. DBSCAN and HDBSCAN naturally produce noise or
outlier points, so the data model needs an explicit policy. The preferred
policy is to retain every face and record whether it is clustered or noise,
while allowing the review UI to show noise as singleton review units if useful.
Discarding noise would make input coverage and comparison reports harder to
interpret.

Anchor-safe behavior also needs an explicit contract. Known faces with
conflicting assignments should not be allowed to merge two identities merely
because an algorithm finds a graph or density path between them. This may be
implemented during graph construction, during cluster expansion, or as a
post-processing validation step, but the choice must be recorded as part of the
algorithm version rather than silently applied to every algorithm.

## DBSCAN

DBSCAN, Density-Based Spatial Clustering of Applications with Noise, requires:

- `eps`, the maximum distance for neighborhood membership;
- `min_samples`, the density required for a core point;
- a distance metric, likely cosine distance for face embeddings;
- deterministic cluster expansion;
- a policy for core points, border points, and noise points;
- optional anchor-safe constraints.

For normalized embeddings, cosine distance can be expressed as:

```text
cosine_distance = 1 - cosine_similarity
```

An existing face-to-face similarity threshold must not simply be copied to
`eps`. DBSCAN's `eps` participates in a density definition, so it must be
calibrated with `min_samples` on the project's labeled evaluation data.

The algorithm would:

1. find neighbors within `eps`;
2. identify core faces with enough neighbors;
3. expand density-connected clusters;
4. attach eligible border faces;
5. mark low-density faces as noise.

DBSCAN can produce arbitrary-shaped clusters and does not require a cluster
count in advance. It is attractive when dense groups should be retained and
ambiguous faces should remain unclustered. It can perform poorly when different
people or appearances have substantially different densities because one
global `eps` and `min_samples` must serve all groups.

### DBSCAN implementation choices

#### Native Go implementation

DBSCAN is small enough to implement directly in Go. This avoids a new runtime
boundary and allows the implementation to reuse the current cosine similarity,
face validation, cancellation, deterministic ordering, and result structures.

The implementation would still need tests against a reference implementation,
explicit noise semantics, and performance work for large face sets. A naive
implementation that calculates all pairwise distances may become expensive;
the existing exact/ANN neighbor-search abstraction should be extended with a
radius-neighbor operation or a suitable sparse graph construction.

#### Existing Go dependency

[`github.com/zhoub/dbscan`](https://pkg.go.dev/github.com/zhoub/dbscan) is a
candidate Go implementation. It uses an application-defined point interface,
which could be adapted to `clustering.Face`. Before adoption, the project would
need to verify its distance behavior, maintenance, determinism, noise output,
license, and performance with high-dimensional face embeddings.

Older Go DBSCAN packages also exist, but their age, Euclidean assumptions, and
limited APIs make them less attractive than a small, repository-owned
implementation.

#### Python implementation

Python's scikit-learn provides DBSCAN with configurable `eps`, `min_samples`,
metrics, and precomputed distances. It returns cluster labels and uses a noise
label for outliers. See the [scikit-learn DBSCAN documentation](https://scikit-learn.org/stable/modules/generated/sklearn.cluster.DBSCAN).

Using it would require a clustering command in the Python worker or a separate
Python process. The Go side would send ordered face IDs and embeddings and
receive labels plus algorithm metadata. The Python environment, package
versions, metric behavior, and numerical output would need to be pinned and
recorded.

## HDBSCAN

HDBSCAN, Hierarchical DBSCAN, builds a hierarchy of density-connected clusters
over varying density thresholds and selects stable clusters. It generally
handles varying density better than DBSCAN and naturally exposes uncertainty
and outlier information.

A useful implementation requires:

- core distances;
- mutual-reachability distances;
- a minimum cluster size;
- a minimum samples setting;
- a minimum spanning tree or equivalent graph;
- a condensed cluster hierarchy;
- cluster stability calculations;
- a flat-cluster selection policy;
- optional membership probabilities and outlier scores.

The result is richer than the current `Result` type. It may include:

- selected cluster membership;
- noise/outlier status;
- membership strength or probability;
- cluster stability/persistence;
- hierarchy or parent-child information;
- selected cluster method, such as excess-of-mass or leaf selection.

HDBSCAN is therefore a much larger implementation and validation project than
DBSCAN. It should not be added as an unverified drop-in dependency merely
because it returns integer labels.

### HDBSCAN implementation choices

#### Dedicated Python `hdbscan` package

The established [`scikit-learn-contrib/hdbscan`](https://github.com/scikit-learn-contrib/hdbscan)
package is BSD-3-Clause licensed and provides HDBSCAN-specific outputs and
features. Its package metadata is available on [PyPI](https://pypi.org/project/hdbscan/).
It depends on NumPy, SciPy, scikit-learn, and joblib and includes compiled
components, so the runtime setup must install and verify compatible wheels or
build dependencies.

This is the strongest initial HDBSCAN option because it is mature and exposes
the algorithm's useful uncertainty outputs. The production run should record
the exact package version and settings because package upgrades can change
cluster selection or border/noise behavior.

#### scikit-learn HDBSCAN

Current scikit-learn releases also provide `sklearn.cluster.HDBSCAN`; see the
[official HDBSCAN documentation](https://scikit-learn.org/stable/modules/generated/sklearn.cluster.HDBSCAN).
This creates a single Python API family for DBSCAN and HDBSCAN and may simplify
dependency management if scikit-learn is already being installed.

The scikit-learn implementation should not be assumed to be identical to the
dedicated `hdbscan` package. Their parameter semantics and treatment of
non-core points can differ. The project should choose one implementation and
pin it rather than allowing users to switch implementations without changing
the algorithm version.

#### Go HDBSCAN dependency

Several Go packages are available, including:

- [`github.com/humilityai/hdbscan`](https://pkg.go.dev/github.com/humilityai/hdbscan),
  an older Apache-2.0 implementation;
- [`github.com/re-frost/hdbscan`](https://github.com/re-frost/hdbscan), an
  extended fork;
- [`github.com/kinn-gg/hdbscan`](https://pkg.go.dev/github.com/kinn-gg/hdbscan%40v0.5.0),
  a newer-looking implementation with cluster selection, probabilities,
  persistence, and outlier-related features.

These should be treated as evaluation candidates, not immediate production
dependencies. Each requires reference-output tests, determinism tests,
cosine-distance validation, memory/performance tests, license review, and
maintenance assessment. A Go dependency that does not expose the hierarchy or
uncertainty information would lose much of HDBSCAN's value while retaining its
complexity.

## Spectral clustering

Spectral clustering is a different type of approach. It constructs an
affinity graph, computes a graph Laplacian, embeds faces using selected
eigenvectors, and then applies a secondary clustering algorithm such as
k-means.

It requires decisions that the current system does not have:

- how to construct the affinity graph;
- whether to use all pairwise similarities or a sparse kNN graph;
- whether weak edges should be thresholded;
- how many clusters to request;
- whether to infer the cluster count using an eigengap;
- which normalized Laplacian to use;
- how to make eigenvector ordering and signs deterministic;
- how to handle disconnected components and outliers.

The main product mismatch is that spectral clustering usually requires a target
cluster count, while this application discovers an unknown number of people.
Automatic cluster-count selection is possible, but it adds another heuristic
and can be unstable across collections.

The computational cost is also higher. Dense spectral decomposition can be
cubic in the number of faces. Sparse graph methods help, but still require
numerical linear algebra and careful memory management.

Spectral clustering would likely require a numerical library such as Gonum in
Go or SciPy/scikit-learn in Python. It should be treated as a research
experiment unless there is a specific need for global graph partitioning that
mutual-kNN, DBSCAN, and HDBSCAN cannot satisfy.

## Dependency strategies

### Native Go implementations

Implementing DBSCAN directly in Go preserves the current service boundary,
avoids Python startup and protocol failures, and keeps all clustering metrics
near the existing code. It also creates direct ownership of correctness,
performance, and long-term maintenance.

Implementing HDBSCAN directly in Go would be much more expensive. Adopting an
existing package may reduce initial effort but adds uncertainty around
algorithm completeness, numerical behavior, maintenance, and distance support.

### Python/scikit-learn for both algorithms

Using scikit-learn for both DBSCAN and HDBSCAN gives one Python API family and
official documentation. It adds NumPy, SciPy, and scikit-learn to the runtime
and requires a new clustering protocol or command.

This is attractive for experimentation and consistent reference behavior, but
it makes production clustering dependent on Python package setup and version
compatibility.

### Dedicated Python HDBSCAN plus native Go DBSCAN

This split uses the simplest native implementation where the algorithm is
small, and the mature specialized implementation where the algorithm is
complex. It limits the Python boundary to HDBSCAN but creates two different
implementation environments and two sets of metric-validation tests.

### Separate experimental Python evaluator

The lowest-risk option is to avoid production integration initially. A tool
would read persisted embeddings and face IDs, run DBSCAN or HDBSCAN, and emit a
versioned result file for comparison with persisted mutual-kNN runs.

This would answer whether either algorithm actually reduces mixed family
clusters, excessive transitive merges, or review burden before introducing
new production dependencies or assignment behavior.

## Run provenance and comparison implications

Every algorithm run should record:

- algorithm and implementation version;
- package name and package version;
- Go or Python runtime version;
- NumPy, SciPy, scikit-learn, and hdbscan versions when applicable;
- metric and metric parameters;
- all algorithm-specific settings;
- exact versus approximate neighbor-search behavior;
- noise and cluster-selection policy.

The comparison report should not assume all algorithms produce equivalent
evidence. In addition to common metrics such as cluster count, size
distribution, purity, consistency, connectivity, mixed clusters, and per-face
movement, it should include algorithm-specific metrics:

| Algorithm | Additional metrics |
|---|---|
| DBSCAN | `eps`, `min_samples`, core-face count, border-face count, noise count |
| HDBSCAN | `min_cluster_size`, `min_samples`, noise probability, membership strength, stability/persistence |
| Spectral | affinity graph settings, requested/inferred cluster count, eigengap, graph sparsity, convergence metadata |

Comparisons must distinguish a face that became a noise point from a face that
moved into a different cluster. Runs with different input face sets should
report common faces and faces present in only one run rather than treating the
partitions as directly equivalent.

## Recommended evaluation sequence

1. Refactor mutual-kNN behind an algorithm registry without changing its
   behavior.
2. Build a standalone Python evaluator using scikit-learn DBSCAN and one
   selected HDBSCAN implementation.
3. Run both against the labeled grouping benchmark and the real evaluation
   collection.
4. Compare pair precision/recall, cluster purity, mixed-cluster count, noise
   rate, cluster-size distribution, review burden, and runtime/memory usage.
5. Implement DBSCAN natively in Go only if its results justify production use
   and keeping clustering in Go is operationally valuable.
6. Keep HDBSCAN in Python unless dependency or deployment constraints make the
   process boundary unacceptable.
7. Defer spectral clustering until a concrete global-partitioning need and a
   defensible cluster-count strategy have been identified.

## Decision criteria

No dependency should be adopted solely because it produces plausible clusters
on a small sample. Adoption requires:

- reference-output agreement or an explained, versioned difference;
- deterministic results for the same ordered inputs and settings;
- cosine-distance behavior appropriate for the face embeddings;
- bounded memory and acceptable runtime at expected collection sizes;
- pinned versions and reproducible installation;
- license compatibility and dependency review;
- explicit handling of noise, uncertainty, anchors, and review state;
- integration with dry-run comparison before any automatic activation.
