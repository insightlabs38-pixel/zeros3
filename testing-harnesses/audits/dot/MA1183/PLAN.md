# MA1183: avoid offload's independent hex-map round trip

The cold offload planner builds root ownership with an observer, then
materializes the full legacy reachability map and reconstructs binary
membership for pack metadata exclusions. Preserve the observer, root
classification, level of validation, sort order, bundle policy, report
and upload/verify/stub sequence. Screen whether binary native marking
and usage avoids materialization in real mixed cold small/large stores.
Test steady local dry-run bytes and atomic loopback S3 receipt separately.
No external remote writes, and no common patch with tier status.
