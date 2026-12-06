# MA100: exact managed-reference lookup and component framing
Baseline DF41 `0b19341d42fc7d41d35b5f1b88e9794040a7d427`. Changes are research patches on audit/dot, not engine edits. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).
 
| Independent mechanism | Measured result |
|---|---|
| Prefix path | One lower bound plus exact neighboring-prefix check; original path handles nonmatches and errors. Byte directory at 512 entries. On 4,096 diffuse entries: about 159→52 ns per lookup, zero allocations, no wire change. |
| Class setup | Reuse the existing identity permutation on unique handles and identities. 65,536 unique entries: 34.27→14.20 ms median in the composite, with near-identical allocation bytes (+1,168 B with the directory). Non-unique geometry did not show the same gain. |
| Component serializer | 64 KiB payload plus six streams: 172,056→98,304 B/op and 4→1 allocations. Header, payload and stream bytes remain exact. |
| Split with fixed caller arrays | Same component: 192→0 B/op, 2→0 allocations, 124→39 ns median. Returned slices continue to borrow the validated input. |
| Structured admission | Exact reservation of the final member slice; all source/decoded/header/Zstd limits and durable ordering unchanged. No asserted native end-to-end win for this isolated adjustment. |
 
**Native replay:** Three local process medians on a fixed CPU. The released 7.86 MB Loop Android DEX decode moved 486→305 ms; allocations 326,123→319,165, bytes 108.87→108.22 MB. Encode allocation fell 205.64→196.95 MB; elapsed was noisy. Json.NET decode median 107→68 ms, but one candidate run took 244 ms, so do not generalize that timing. These are local codec measurements, not signed serving, storage or S3 latency.
 
**Exactness:** 48 native whole-byte roundtrips and same meta/ordered component hashes across eight genuine DEX/CLR producer binaries and six settings. 579,000 prefix, 106,000 class and 6,400 framing comparisons; component geometry, accepted output and order remained exact. Publish compact transcripts without fixture binaries. 
   
**Next:** Profile of Loop encoding shows Next/Append alone account for about 79% of sampled allocation objects across the process. MA101 should tackle bounded caller/spool scratch and its exact effect on ingestion before any wire or buffering change.

The isolated ablations confirm that full-key search alone helps, and the first-byte directory helps further on diffuse large tables. One adjacent-pair comparison is a small construction-only change, not a measured native bottleneck by itself. Independently replacing reflective stable sort of duplicate handles with a typed total-order sorter reduced 65,536-entry duplicate-class construction from about 50 to 37 ms in isolation (106,000 exact lookup comparisons). That separate patch is not in the native measured composition. No spool/window I/O policy changes were qualified here.

Qualification: 22 focused existing top-level tests, seven cases under race, vet, standalone Go build, and 492,515 bounded fuzz executions passed. A first root-suite setup missed three checked-in fixture paths; restaging the exact pinned fixtures resolved it. Full root suite and remote/signed serving were not run.
