# MA149: exact constant-time recency for authenticated remote indexes

A warm sidecar lookup searched and shifted the entire recency slice while
holding the cache lock. A last-hit shortcut fixed repeated MRU but did not fix
Zipf or uniform traffic. Private linked nodes keep exact LRU, and the index
returned to readers does not own neighboring links.

| Warm cached stubs | Access | Existing | MRU-only control | Linked |
|---:|---|---:|---:|---:|
| 16 | Uniform | 74 ns | 74 ns | 39 ns |
| 512 | Uniform | 872 ns | 933 ns | 46 ns |
| 8,192 | Uniform | 17.87 µs | 18.43 µs | 82 ns |
| 8,192 | Zipf | 27.68 µs | 28.13 µs | 61 ns |
| 8,192 | MRU | 29.62 µs | 31 ns | 35 ns |

These medians are warm calls on authentic, digest-checked sidecar indexes
installed under distinct local stub paths. They measure the cache, not
remote GETs, object throughput, WAN latency, or parsing. Six process cohorts,
36 paired cells per shape; no warm allocation in any 512/8,192-stub cell.
Isolated retained bookkeeping costs an extra 27.75–29.00 B/stub, distinct
from encoded bytes billed to the 32 MiB cache budget and immutable parsed rows.

The patch keeps path/digest identity, verified cold loads, recency order,
eviction/accounting (including a sole oversized resident), and the first
concurrent installation's object. It changes no wire format, authenticated
payload logic, disk state or network requests. Production source is archived
as a patch; branch-root engine unchanged.
