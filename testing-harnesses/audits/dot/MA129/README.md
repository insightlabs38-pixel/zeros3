# MA129 complete: reuse the opened verification handle
Select the single-handle change as an audit patch. Keep the integrated repack gate separately as qualified, not selected. No branch-root source or pack wire format changed.

Four local pack controls used DEFLATE, raw, blocked, and native codecs. A full verification consistently went from two engine-level opens to one, with one layout scan in either case. The combined gate prototype cut accepted recheck work from three opens and two layouts to one of each. Early rejections still did one open and one layout with no accepted body callbacks. Counters cover just the verifier/preflight subpath, not planning or the complete repack. The lab isolates check invocation, not syscall counting or compressor CPU.

On six matched confirmation rounds of the combined prototype:
- Tiny retain: 11,321 to 6,913 allocated B/op, 50 to 27 allocations, 0.82× median paired time.
- Small retain: 70,914 to 45,254 B/op, 50 to 27 allocations, 0.93× time.
- Raw retain: 222,727 to 213,839 B/op, 49 to 26 allocations, 0.96× time; the initial panel had a 1.12× result.
- Rejected raw and small cases showed 1.26× and 1.31× even though work counters and allocation counts matched; the first panel had 1.05× and 1.03×. The apparent change is unresolved, not proof of a production penalty or speedup. The gate is available for mixed workload A/B rather than composed by default.

The remote body test fully verified one native-codec offloaded pack: 65 entries, 4,456,452 logical bytes, and 1,364,487 stored bytes. The local, offloaded baseline, and offloaded candidate receipts agreed including ordered logical and stored digests. Repack tests exercised identical, mixed unchanged, compressible and damaged-source cases, including publication and quarantine rules. The first CLI run could not obtain VCS stamps from the disposable directory; the same test passed with stamping disabled. Targeted race, standalone build and vet passed on the combined prototype; the selected same-handle source also passed standalone scan controls. No production cloud/bucket or physical I/O latency was measured.
