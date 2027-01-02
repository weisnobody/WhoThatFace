Changes to the Cluster Comparison report

# Additional Items

Applies to all format types

* Rather than using "Candidate" for the name of what we are comparing to the base, let's use "Comp"
* In the comparison section
  * Add a breakdown of counts of faces with assignments by provisional and system
  * Add counts of clusters with multiple people in the cluster
    * all assignments
    * provisional assignments
    * system assignments
    * user assignments
* In the overview section
  * Add a "Same clusters" count which shows the count of clusters used by both Base and Comp
    * The contents of the clusters don't need to be the same
  * Add a "New clusters" count which shows the count of new clusters in Comp (that aren't in "Base")
  * Add a "Not Used clusters" count which shows the count of clusters from Base not used by the Comp cluster
  * Add a "Clusters Same" count which shows the count of clusters that have the same faces in both
  * Add a "Clusters Out" count which shows the count of clusters that had faces removed from Base (that still had some faces in Comp)
  * Add a "Clusters In" count which shows the count of clusters that had faces in Comp that did not exist in the Base cluster (do not count new clusters in Comp)


# Text #

Adjustments to the Text output

* Change the text output to:
  ```text
Overview
  Stat                 Amount
  -------------------  ------
  Faces                  3111
  Unchanged faces        1813
  Moved faces            1298
  Newly clustered           0
  No longer clustered       0
  Splits                   24
  Merges                    0
  
Comparision
  Stat               Base    Comp
  -----------------  ------  ------
  Common faces         3111    3111
  Only In                 0       0
  Clusters              712     894
  Singletons            551     684
  Multi Face            161     210
  Mixed clusters          5       3
  Avg purity          30.4%   97.4%
  Avg consistency     14.2%   14.9%
  Avg connectivity   100.0%  100.0%
  Proposed Clusters     707     891
  Assignments          1121    1266

Size Distribution
  Faces  Base  Comp
  -----  ----  ---- 
      1   551   684
      2    59    88
      3    23    28
      4    10    15
      5     9    10
      6     6     6
      7     4     4
      8     1     1
      9     2     2
     10     3     3
     11     7     9
     13     3     4
     14     1     2
     15     2     3
     16     1     1
     17           2
     18     2     2
     19     3     2
     20           1
     21     4     2
     22           1
     23     2      
     24     2     1
     26           2
     27     1     1
     28     1     1
     29     3     4
     32     1      
     33     1     1
     34           1
     35           1
     36     1     1
     37     1     1
     38           1
     40     1      
     42           1
     44           1
     47     1      
     49     1      
     51           2
     53           1
     54           1
     55           1
     58     1      
     68     1      
     69     1      
     89     1     1
    606           1
   1021     1      
  ```
* For the "Cluster overlaps" list, 
   * unless `--full-list` is included in the arguments, only include clusters where `intersection` != `base.size` != `candidate.size`
   * Make the output be:
      ```text
Cluster Overlaps:
  Base Cluster                          Comp Cluster                          Intersect  Jaccard  Size  Comp  People  Comp
  ------------------------------------  ------------------------------------  ---------  -------  ----  ----  ------  ----
  01a12e89-dcfe-7001-a3c0-ed37083c1b62  01a12e8a-2c65-7001-babf-13235313cde5          1    0.011    89     1       x     x
      ```
      * The "Size" column is the size of the base cluster and the "Comp" right after it is the size of the comp cluster
      * The "People" column is the number of people in the base clusters and the "Comp" right after it is the number of people in the comp cluster
      * Is "Size" the number of faces?  If so, let's change the header to "Faces".
  * Sort the list by base cluster, base size, comp size, base people, comp people
* For the "Proposed-person changes" list, 
   * set it up so the display follows that defined for "Cluster Overlaps"
   * If the person is named, use their name rather than their id; If they have no name, just use the short version of the id
   * Is the "Intersection" value in this more correctly just the "Size" / number of faces?  If so, use "Faces" as the header
   * The contents of this list has two formats
   * If there is no proposed person for either cluster, show it as "None"
* For the "Face movement" list,
   * set it up so the display follows that defined for "Cluster Overlaps"
   * unless `--full-list` is included in the arguments, only include items that are different between the two clusterings (i.e. if the face is in the same cluster on both runs, would not be listed)
   * Add Add person's name as the first column, if they have no name,  use the short version of the id

# CSV and JSON

* Name changes from the above should be applied to the CSV and JSON versons as well
* The CSV and JSON outputs do not use the `--full-list` option added for the text version.  All rows should be included.
* In the cluster_overlaps and proposed_person_changes sections, add a people section with three values
  * both: people that show up in both clusters
  * base: people that only show up in the base cluster
  * comp: people that only show up in the comp cluster
  * Use a semicolon seperated list for the csv output
  * For JSON:
    ```json
"people": {
  "both": [
    "person a"
  ],
  "base": [
    "person b", 
    "person c"
  ],
  "comp": [
    "person d"
  ]
}
    ```
    * Omit sections if they are empty
* Add a person name and person id values to the face_movement entries 
  * For JSON, use a "person" object with "id" and "name" fields

# JSON

* Put the cluster_overlaps, proposed_person_changes and face_movement sections as the last fields in the JSON output.
* Group the values in objects for the different runs for the Run, Overview, Comparison and Size distribution:
  ```json
{
  "command": "cluster compare",
  "result": {
    "runs": {
      "base": {
        "id": "01a19034-1a8a-7000-831d-9c3bf9dc98bc",
        "status": "superseded",
        "algorithm": "mutual-knn",
        "algorithm_version": "mutual-knn-v1",
        "k": 40,
        "similarity_threshold": 0.44999998807907104,
        "neighbor_search_method": "exact",
        "candidate_scope": "all"
      },
      "comp": {
        "id": "01a1935b-7a29-7000-a225-a86cf6fd5db2",
        "status": "superseded",
        "algorithm": "mutual-knn",
        "algorithm_version": "mutual-knn-v2-anchor-safe",
        "k": 10,
        "similarity_threshold": 0.44999998807907104,
        "neighbor_search_method": "exact",
        "candidate_scope": "all"
      },
    },
    "compatibility_warnings": [
      "run configuration differs: algorithm, k, threshold, or search method"
    ],
    "overview": {
      "total_faces": 3111,
      "common_faces": 3111,
      "unchanged_faces": 1813,
      "moved_faces": 1298,
      "newly_clustered": 0,
      "no_longer_clustered": 0,
      "splits": 24,
      "merges": 0
    },
    "comparison": {
      "base": {
        "faces": 3111,      
        "faces_only_in": 0,
        "clusters": 712,
        "singletons": 551,
        "multi_face_clusters": 161,
        "mixed_clusters": 5,
        "cluster_size_distribution": { },
        "average_purity": 0.3035121040230387,
        "average_consistency": 0.14178825588373656,
        "average_connectivity": 1,
        "proposed_person_clusters": 707,
        "assignments": 1121,
      },
      "comp": {
        "faces": 3111,      
        "faces_only_in": 0,
        "clusters": 894,
        "singletons": 684,
        "multi_face_clusters": 210,
        "mixed_clusters": 3,
        "cluster_size_distribution": { }
        "average_purity": 0.9736837377684229,
        "average_consistency": 0.1494423856404537,
        "average_connectivity": 1,
        "proposed_person_clusters": 891,
        "assignments": 1266,
      },
  ```
