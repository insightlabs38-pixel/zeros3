# MA162: Materialize only the timestamp on verified LIST misses

Selected as a reusable patch, not landed in the engine. The binary reader
still validates the whole manifest, including length totals and chunk-list
identity; the caller still confirms the exact journal SHA before responding.
LIST skips only constructing per-chunk objects and hex strings it never uses.
Other binary callers still materialize all fields. Legacy JSON, served-cache
peek/no admission and response semantics are unchanged.

A LIST with at least 16 object entries may reuse one existing pack handle
within the request. It closes on completion or error. XML slices receive an
exact capacity for the already selected objects and common prefixes; cursor
string reuse was tested but not selected. No new persistent fields or cache.

| Native same-response holdout | Time ratio, selected arm | Allocations before → after |
|---|---:|---:|
| 93 chunked objects, binary loose | 0.370× | 3,695,024 → 942,512 B |
| 93 chunked objects, binary sealed | 0.378× | 3,668,240 → 891,440 B |
| 1,000 results, small binary sealed | 0.595× | 2,441,544 → 1,925,328 B |
| 1,000 results, small binary spread across packs | 0.821× | 2,441,064 → 2,026,224 B |
| 1,000 results, small legacy JSON | 0.710× | 2,216,232 → 1,899,968 B |
| 93 chunked objects, legacy JSON | 0.988× | 3,894,320 → 3,860,440 B |

The times are medians of paired ratios, not quotients of time medians.
The large-object data used 93 distinct committed manifests (192 chunk refs
per object), including copies sharing immutable chunks. No timing claim is
made for small, empty or group-only responses; their exact XML is checked.
This is warm in-process real storage, not a network or remote-tier benchmark.
