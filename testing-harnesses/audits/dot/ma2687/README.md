# MA2687: decode export-side stored manifests once

Apply `stored-manifest-single-decode.patch` on the exact MA2683 engine.
Packed data already passed the same content-digest check in the ordinary
CAS reader. Loose fallback still hashes exact bytes before accepting a
manifest. Both still validate format, UUID, chunk bounds, and total length.
The manifest returned to legacy copy is still fully materialized.

420 actual curl manifests in each lane, median of five isolated scans:

| Stored form | Stock | Once |
|---|---:|---:|
| Packed | 1.499 ms / 595 KB / 5,880 allocs | 1.347 ms / 390 KB / 4,200 allocs |
| Loose | 2.228 ms / 898 KB / 6,300 allocs | 2.057 ms / 692 KB / 4,620 allocs |

All 840 raw records and parsed manifests matched; a loose record
offered under the wrong digest still rejects with the same error.
Three focused checks and the same three race checks passed, including
canonical export and DF89/90 restore lifecycles. No full-export timing claim.
