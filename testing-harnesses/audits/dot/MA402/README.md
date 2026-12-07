# MA402: real optimizer cache packs, reclamation and return cost

**Complete. Do not select eager cohort eviction.** Materialized shadow stores using full native ZPC1 frames and native raw pack builders. Reopened every pack, unlinked each all-dead pack, and validated every remaining frame using the native reader, content hash, expected full bytes and ZPC1 header. No live cache was removed. Actual filesystem allocation, not 4 KiB rounding alone.

| Transition | Loose per-frame sweep | Whole kind | Kind split at 64 KiB | Kind + birth |
|---|---:|---:|---:|---:|
| Sketch switch: retained allocated B | 221,184 | 466,944 | 90,112 | 24,576 |
| Default restored: prior survivors missing | 98/98 | 30/98 | 56/98 | 98/98 |
| Locality switch: retained allocated B | 856,064 | 1,003,520 | 585,728 | 495,616 |
| Edited default restored: prior survivors missing | 113/113 | 0/113 | 30/113 | 113/113 |

The last rollback needs 478,146 wire bytes absent from the birth layout, and zero from the kind layout. These are lookups against previous independently materialized snapshots, not observed application misses or encoder time. The loose comparator is a hypothetical exact-unused sweep, not the production age/space policy. The snapshots rebuild from all observed versions; they do not simulate cascading misses or actual durability and are not write-amplification measurements.

Conclusion: birth cohorts are a useful *reclaim unit*, not sufficient *eviction policy*. Preserve at least the previously used settings under available budget or admit selective carry-forward by avoided encoder cost per retained byte. Test cold and warm rollback across commits, strict budget, corruption and restarts before offering a live layout.

Reproduce on the MA382 overlay: copy the test to the native root, run `go test -run '^TestMA402ShadowCohorts$' -count=1 -v`. All experiment files are temporary.
