# Prompt #

* What are the "Proposed-person changes" and "Face movement" sections fo the overview report conveying?
* In the "Proposed-person changes" section of the comparison report there are two variations; What are the differences indicating? Two
  examples are:
    1. `01a17988-aace-7007-a49d-eaacc7cd187e -> 01a18f3f-d2c3-7003-93a5-a19bc2bfd3d4:  -> 01a17989-712a-7003-86fc-1abc3127f7a1 (intersection=1)`
    2. `01a17988-ab6f-7002-b844-e1e75491c47b -> 01a17988-ab6f-7002-b844-e1e75491c47b: 01a19034-2c67-7000-9771-7fdcd8b8d3a9 -> 01a17989-712a-
       7010-87b6-9ba1b4704594 (intersection=6)`

# Response #

I’ll trace the comparison data model and renderer so I can explain these sections precisely, including what the cluster keys, person IDs, and intersection counts represent.


## Proposed-person changes

This section compares the proposed identity attached to overlapping clusters between the base and candidate runs.

Format:

```text
base-cluster -> candidate-cluster: base-proposed-person -> candidate-proposed-person (intersection=N)
```

* intersection is the number of common face IDs shared by those two clusters.
* Cluster keys are generated from cluster membership, typically using the first face ID in the cluster. They are not person IDs and should not be treated as stable identity labels.

### Example 1

```text
01a17988-aace-7007-a49d-eaacc7cd187e -> 01a18f3f-d2c3-7003-93a5-a19bc2bfd3d4: -> 01a17989-712a-7003-86fc-1abc3127f7a1
(intersection=1)
```

* The blank value before the arrow means the base cluster had no proposed person.
* The candidate cluster, sharing one face with the base cluster, now proposes: `01a17989-712a-7003-86fc-1abc3127f7a1`
* So this indicates a newly introduced proposed identity for that overlapping cluster.

### Example 2

```text
01a17988-ab6f-7002-b844-e1e75491c47b -> 01a17988-ab6f-7002-b844-e1e75491c47b: 01a19034-2c67-7000-9771-7fdcd8b8d3a9 -> 01a17989-712a-7010-87b6-9ba1b4704594 (intersection=6)
```

* Here, the same cluster key remains in both runs and six faces overlap, but the proposed person changed from one person ID to another.
* That indicates an identity-proposal change, not necessarily a face movement. The cluster may contain the same faces while its proposed identity was recalculated differently.

## Face movement

This section compares cluster membership on a face-by-face basis.

Each row reports:

* face ID;
* source/base cluster;
* destination/candidate cluster;
* source and destination cluster sizes;
* movement classification.

Typical classifications are:

* unchanged: the face remains in the same cluster key;
* moved: the face exists in both runs but belongs to different clusters;
* newly-clustered: the face appears only in the candidate input or was unclustered in the base;
* no-longer-clustered: the face appeared in the base but not the candidate, or is no longer assigned to a candidate cluster.

The important distinction is:

* Proposed-person changes describe a change in the cluster’s suggested identity.
* Face movement describes a change in the cluster membership of individual faces.

A face can therefore be:

* unchanged in cluster membership but affected by a proposed-person change;
* moved to another cluster while retaining the same proposed person;
* both moved and associated with a different proposed person;
* newly clustered without having a prior proposed identity.

# Misc

* [Jaccard](https://en.wikipedia.org/wiki/Jaccard_index): statistic used for gauging the similarity and diversity of sample sets. It is defined in general taking the ratio of two sizes, the intersection size divided by the union size, also called intersection over union