Please review and ask any questions before we start working on these changes:

1. Let's add the following stats:

* photos: multiple_collections (count of photos that are in multiple collections)
* Show a histogram for people_in_multiple_clusters.
	* On the text reports, show the count of clusters and the number of faces that are in that number of clusters
	* For the web report, show a histogram chart.
	* Don't include cluster counts of 1
* Add histogram for multi_face_clusters, just like described above for people_in_multiple_clusters, showing the number of clusters with the relevant number of people
	* Related to multi_face_clusters, is it "face" or person that it has multiples of?
* Add histogram for mixed_clusters, just like described above for people_in_multiple_clusters, showing the number of clusters with the relevant number of people
* Add histogram for faces_in_clusters, just like described above for people_in_multiple_clusters, showing the number of clusters with the relevant number of faces (likely needs to be buckets.  Since)
	* Need to look at the distribution to see what makes sense for bucket size with the understanding that as more photos get added, it may change.
	* Maybe look at the distribution and perhaps we need to have several groups with different bucket sizes?
	* Outliers may need to be put on their own.  For example, each of the collections' largest_cluster count represents maybe a 1/3 of all faces (just a guess).  If there's large caps between the bulk of the cluster sizes and the outliers, put each outlier on as their own entry in the histogram
* Before the "people_in_multiple_clusters" item, add a "people_in_single_cluster" item showing the count of people only in 1 cluster
* add a column to the end of the tables with for percentages and where applicable show the % of the appropriate total (like for people_with_faces, the percentage would be of people_records; people_records is a total so the percent cell would be blank)
	*  for the other people stats, most should be based on the people_with_faces number

2. Changes

* For the default text view, show the stats in fixed with tables, one item per row (like sqlite's "column" mode).
* Let's changed linked_faces to assigned_faces, unlinked_faces to unassigned_faces
* Provisional_people is showing a number larger than people_with_faces.  That count is including the count of people without faces, but it should not include them.
* Some of the tables in the markdown and text versions (like in the "Cross-collection clusters" table rows for "Clusters by collection count" and "Collection combinations" show info as a `map[XXXX]`.  Split those up so the values are on their own row.  Like:
	```
| Clusters by collection count | 992 |
| Clusters by collection count 1 | 874 |
| Clusters by collection count 2 | 117 |
| Clusters by collection count 3 | 1 |
	```
* When showing IDs in the text, web, and markdown versions only show the typical 8 characters
* Put the "Total" section after the collection sections.
* For the tables in markdown and text view, make seperate tables for the items rather than having a "Section" column.  
	* For markdown, use the section value as the header for a 3rd level header (like `### Photos`).
	* For the text view, use the headers like you have now and indent the tables by 2 spaces.  Add a blank line between sections and 2 lines between collections and the like.
* add "help" (and "-h") capabilities to the "report" command on the CLI to show options.

