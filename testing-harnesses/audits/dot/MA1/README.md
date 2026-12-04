# MA1: overview, CDC, loose CAS and direct pack ingress
**Verdict: EFFECTIVE in native binary-manifest encoding; CAS path candidate is allocation-only at the measured native scope.**

- Pin: DF31 close `48f26a3`; source/test files match qualified `ce93ff3`. Go 1.27.0.
- Reviewed `zeros3.go` lines 1–2187, from package overview through `packSink.Abort`, including durability and publication claims. Read `ingestStream` and binary-manifest encoding as ancillary scope, not additional coverage.
- Complete stable-format changes: none. These patches are independent Go helper implementations; persistent bytes should be identical.

| Native test-binary lane | Incumbent median | Candidate median | Allocation change |
|---|---:|---:|---:|
| Decode one valid digest | 63.24 ns | 39.03 ns | 32 → 0 B, 1 → 0 allocs |
| Binary manifest, 64 references | 7.07 µs | 5.66 µs | 4,920 → 2,840 B, 68 → 3 allocs |
| Binary manifest, 1,024 references | 103.21 µs | 81.42 µs | 73,912 → 41,112 B, 1,028 → 3 allocs |
| Build one loose-CAS path | 431.85 ns | 354.60 ns | 240 → 192 B, 3 → 2 allocs |
| Loose CAS present, warm | 3.108 µs | 3.118 µs | 1,048 → 1,000 B, 9 → 8 allocs |
| Same-shard miss, warm | 2.395 µs | 2.297 µs | 640 → 592 B, 6 → 5 allocs |

All timings are six-run medians; paths, filesystem fixtures and cases are in [the method](METHOD.md). CAS hit and miss ranges overlap: no reliable native latency improvement. The decode patch has a clear native encoder effect despite a negligible likely system effect for objects with few references. No disk byte savings or signed-workload speedup measured.

1. Advance **MA1-001** for integration review. Fast path decodes directly into a fixed digest array. Wrong-length inputs retain the original decoding/error priority; mixed-case hex behavior is unchanged.
2. Keep **MA1-002** as a secondary choice, not an ingest performance claim. It assembles the pre-cleaned relative layout on the stack and retains `filepath.Join` semantics.
3. Read [reproduction instructions](REPRODUCE.md) and [qualification receipt](raw/qualification.txt). Full root suite, hardware-media and real-provider tests not run.
