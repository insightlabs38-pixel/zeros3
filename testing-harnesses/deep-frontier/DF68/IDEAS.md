# DF68 ideas and negative findings (stable IDs)

| ID | mechanism | evidence | risk / dependency | next step | owner |
|---|---|---|---|---|---|
| D68-L | LIST rows still read and verify every manifest for LastModified | after DF68 the 1000-key handler profile is `manifestCreatedAt` 84%, XML encoding ≈10% (raw/profiles.txt) | namespace/journal representation; out of response scope | namespace-resident creation time (D57-L, D66-L) | namespace |
| D68-P | Negative: pooled LIST body buffer (`sync.Pool`, ≤1 MiB returned) | handler/1000 0.88×, but wire/1000 1.04× (7 rounds) against an A/A of 0.96×; 898 → 663 KB/op | retains up to 1 MiB per idle P; no end-to-end gain | none | - |
| D68-S | Marginal: SWAR (8 bytes per test, perf-book §10.4) plain-run scan before the table escaper | component: 30 B plain key 30 → 21 ns, 954 B key 529 → 399 ns, escaped key 52 → 57 ns; escaping is ~4% of LIST | bit-trick code for ≈1% of LIST | revisit only if long-key listings dominate | response |
| D68-C | Content-Length on XML bodies | length is known before the single write; today net/http sets it only for bodies ≤2 KiB and chunks larger ones (now one chunk) | client-visible header change; no CPU case | adopt only with a client-profile decision | API |
| D68-B | Bounded streaming body (creation-time pre-pass, flush every 32 KiB) | caps peak body memory for escape-heavy pages (1000 keys of 1 KiB `"` ≈ 5 MiB) | ~7 chunked writes per typical page instead of 1; the typical body (224 KB) matches the prior row-struct footprint | consider if escape-heavy LISTs appear in practice | response |
| D68-M | ListParts, ListMultipartUploads and DeleteObjects still build row structs (ISO time string, quoted ETag) before `appendXML` | ~2 small allocations per row; these operations are dominated by journal/commit work | none | stream rows like LIST if a profile shows them | multipart |
| D68-E | No CPU PMU in this container (`/sys/bus/event_source/devices` has no `cpu`; `perf` absent) | all figures are wall clock, B/op, allocs/op and pprof | - | rerun the A/B with `perf stat` on a host with counters | - |
