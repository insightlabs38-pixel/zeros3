# MA216: Reuse the last quoted ETag within a LIST response

**Select one-slot ETag reuse.** Each rendered row keeps its checked
manifest timestamp, exact ETag spelling, size, key encoding and order.
The renderer holds only the previous ETag and its quoted XML value;
no cross-request state or format changes. Empty tags still render as
two quotation marks. Reuse checks exact string equality.

| 1,000 rows, signed XML | Cumulative heap/request, stock -> one-slot | Allocations/request |
|---|---:|---:|
| Same content | 2,066,537 -> 2,018,581 B | 16,158 -> 15,159 |
| Runs of eight | 2,066,534 -> 2,024,501 B | 16,158 -> 15,282 |
| Unique content | 2,066,553 -> 2,066,545 B | 16,158 -> 16,158 |
| Cycle of eight, no adjacent match | 2,066,591 -> 2,066,553 B | 16,158 -> 16,158 |

For 128 repeated-body rows, 127 allocations and 6,096 B were saved.
Median endpoint time on 1,000 repeated rows was 4.67 -> 4.47 ms;
short and unrelated-content timings varied. No general latency claim.

**Preview only:** timestamp reuse saved 42–86 allocations per 1,000
rows on these stores; no consistent latency benefit. Its 540 precision
cases matched the unmodified formatter including UTC conversion and
wide years. Eight direct-mapped verified slots caught another ~372
repeats in the non-adjacent cycle, but not all eight literals due to
collisions, and offered no material gain on ordinary/repeated runs
over one slot. Use profile evidence before adding a larger cache.

All 3,072 basic and 1,152 strata timed in-process signed replies matched
full XML SHA, status and length within each independently seeded fixture
(setup traffic excluded). These are actual ext4-backed namespace reads,
not network throughput tests. Exact selected source and focused DF45
producer/signed LIST race, standalone/vet and zero-fuzz receipts below.

Selected source SHA-256:
2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93.
Pinned native LIST/large overlay/DF45 producer race PASS (29.458 s);
standalone build, file vet and zero-fuzz byte reconstruction PASS.
