# MA4660: native format-aware packing budget

Two genuine v1/v2 writers, 4 KiB ext4 and the MA4646 tiny/mixed
corpora. For every pack, the writer's existing format-specific framing
accessor predicted exact logical bytes; persisted indexes and all SHA
checks passed. The real ext4 allocation tables matched normal/race.

For 1,024 tiny rows, the v2-aware 4 KiB cap made 103 files and
421,888 allocated bytes, rather than the 114 files and 466,944 bytes
seen with a conservative v1 header estimate on v2. The mixed corpus
forces 205 oversized singles under the hard 4 KiB cap. Giving an
oversized first record only its minimum rounded-block space allows
following tiny rows to share its already-paid allocation:

| Mixed records, native v2 | Files | Allocated |
|---|---:|---:|
| Hard 4 KiB plus oversized singletons | 411 | 2,523,136 B |
| Elastic 4 KiB | 206 | 1,683,456 B |
| Hard 8 KiB | 205 | 1,679,360 B |
| Hard 16 KiB | 103 | 1,679,360 B |

Elastic is close to, not better than, hard 8 KiB for this mixture.
File count, future survivor placement and transaction overhead still
matter. No inferred whole-store, read-latency or production default.
