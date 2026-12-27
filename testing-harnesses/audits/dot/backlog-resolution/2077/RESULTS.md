# Actual Delta classic checkpoint + suffix restores without preceding JSON

Three independent selected closures validate real retained delta-rs producer checkpoint rows (live add/metadata/protocol), exact suffix JSON actions, all target data file sizes/SHA/path and actual independent DeltaTable rows/schema. Copy deliberately excludes every preceding JSON log; checkpoint2 uses reader discovery without the later _last_checkpoint pointer, checkpoint4 uses original final pointer. All exact 1,020 rows and target default version; missing contiguous suffix refused. No engine patch, v2 sidecar/DV/catalog-managed support or native checkpoint parser claim.

| Checkpoint→target | Actual live data files | Metadata checkpoint+suffix B | Full original JSON prefix B |
|---|---:|---:|---:|
|2→3|5|18,736|8,889|
|2→4|3|22,335|12,488|
|4→4|3|17,232|12,488|

For this tiny table checkpoint overhead exceeds the full JSON prefix, yet exact restoration without earlier logs is possible. Real larger log/checkpoint workload is needed for resource pricing; do not infer a universal metadata-size improvement. Exact original producer archives and checkpoint SHA are in 2073, no duplicate binary archive. This is substantive prerequisite evidence for a future native Delta reader, not production support.
