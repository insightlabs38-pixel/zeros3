# 178: Native append digest-state cache pressure and phase changes

Independent DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. The native append cache holds 4096 immutable digest-state records; misses reconstruct and independently verify the existing full object before continuing. Test scan resistance at original state capacity, and compare a fixed memory expansion without weakening any digest verification or durable publication.

Actual native append operations on independent keys, authentic CLDR bytes, all final bodies compared after reopening and native deep verify. Scan pattern: 64 independent 1MiB streams, each primed with a second append, followed by 4224 new small streams, then revisit hot and recent streams. Uniform: 4224 independent short streams, repeated scan. Warm control: 64 large streams and 128 small streams, fits capacity. Phase-change holdout: 3072 primed old streams then 3072 different small streams, followed by two complete passes over the new set; the new set fits the original capacity and should not inherit permanent old priorities.

Arms: current LRU; two resident classes (probation and protected, max 75% protected, transfer class to new manifest digest on a successful append); same with a bounded 4096-entry ghost directory detecting recently evicted digest reuse; simple 8192-state LRU comparator at the same fixed workload cardinalities. None changes persisted state, authorization, digest checks, or maximum native append body geometry.

| Workload | Original LRU rereads | SLRU | Ghost 2Q | 8192 LRU |
|---|---:|---:|---:|---:|
| Scan, hot revisit |64|0|0|0|
| Uniform |4224|4224|4224|0|
| Warm |0|0|0|0|
| Shift round one |0|3072|3072|0|
| Shift round two |0|3072|0|0|

The large-object scan benefit is real: original median 203ms and 3.19MB of transient allocations versus SLRU 2.62ms/0.88MB, ghost 3.07ms/0.83MB, larger LRU 2.48ms/0.85MB. The phase-change test invalidates static SLRU as a default even though the initial scan was strongly positive. Ghost admission fixes sustained thrashing, but it still adds one complete phase-change miss pass. Uniform and warm wall are noisy, so the exact reread counts and verified results are the primary evidence. Larger LRU removes all misses in these specific workloads at a larger capacity; it is not a same-budget win and the workload deliberately straddles 4096 rather than 8192. A fixed increase alone does not address arbitrary cardinality.

Ordinary native panels and separate phase-change holdout all pass; actual cache entry count never exceeds each arm's declared limit; original-size SLRU and ghost producer identities verified and all three experimental diffs independently replay exactly. No native default accepted. Retain the larger capacity as a useful budget comparator, and evaluate cost-weighted adaptive recency with realistic stream cardinality and memory accounting rather than favoring the initial synthetic scan. Relevant primary work: [ARC (FAST 2003)](https://www.usenix.org/conference/fast-03/presentation/arc-self-tuning-low-overhead-replacement-cache), dynamic recency/frequency balancing rather than a fixed division; [CAR (FAST 2004)](https://www.usenix.org/conference/fast-04/car-clock-adaptive-replacement), scan-resistant queue adaptation with less hit-path movement; [Learning-Augmented Heuristics (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/xia), objective and adaptation stability tradeoffs. None directly handles a state cache whose object identity changes on every append; preserve digest-bound replacement semantics in any adapted design.

Reproduce with the exact owner engine, then one experimental patch per disposable source. Ordinary tests use the two Go files in code/; for the larger comparator use the two .txt variants renamed to .go (workload sizes explicitly fixed). Standalone ordinary qualification only; no full gate or cumulative work.
