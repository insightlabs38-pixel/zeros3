# MA56: Offline memory controls and exact read-cost cache

**Verdict: EFFECTIVE.** DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, `zeros3.go` lines 88,660–89,562. The audit covers offline authority CLI memory policy, optimizer graph/cache data, and exact closure-key generation. It also reads the adjacent `rgEval.readCost`, `rgPlanCache.put/get` and optimizer save callers. DF40 remained active, so no unclosed source was used.

## Resource correctness

- With `GOGC=off`, Go's unsigned runtime metric contains the signed value −1. The old follower clamped it to positive MaxInt64, then silently lifted a 32 MiB memory-limit request to MaxInt64. The signed interpretation restores Go's size-triggered collections. In one controlled 96 MiB temporary-allocation run the limit stayed at 32 MiB, triggered three automatic collections instead of zero and peaked at 41,960 versus 112,556 KiB RSS. The limit is still soft; the RSS numbers are not a guarantee.
- A large positive `-max-memory-mib` can overflow a signed MiB-to-byte shift and silently become negative (no setting) or zero. The CLI now refuses nonrepresentable sizes before shifting. The largest legal value, zero and explicit `GOMEMLIMIT` precedence pass independently. Each stock defect reproduced in a subprocess; each independent patch fixed only its own failure.

## Cache experiments

Five matched runs per stock/selected case (median); the largest inputs still write only the canonical 131,072 retained rows.

| Workload | Stock → selected, time | Stock → selected, allocated/op |
| --- | ---: | ---: |
| Tiny closure key | 212 → 161 ns | 72 → 0 B |
| Shared closure key | 591 → 388 ns | 360 → 0 B |
| Wide closure key | 3.36 → 3.29 µs | 3,536 → 2,344 B |
| Pathological raw terminal fanout | 7.90 → 7.94 µs | 5,904 → 5,864 B |
| Over-cap selected closure refusal | 11.17 → 10.96 µs | 11,520 → 12,392 B |
| 8,192-row save, sparse used group | 9.46 → 5.07 ms | 3.64 → 2.04 MB |
| 131,169-row save, sparse used group | 182.63 → 119.89 ms | 51.09 → 20.24 MB |
| 131,169-row save, high redundancy | 118.06 → 59.38 ms | 37.19 → 19.51 MB |
| 393,216-row save, sparse used group | 554.08 → 122.19 ms | 76.48 → 25.46 MB |
| 393,216-row save, forced equal first byte | 832.52 → 172.46 ms | 68.63 → 17.61 MB |
| Warm native authority optimizer | 6.313 → 5.501 ms | 5.48 → 5.48 MB |

The live optimizer fixture is small and benefits little in allocation; the five matched time ratios were 0.78–0.99. Its allocation profile attributes under 1% to persistent-key lookup, so do not attribute the whole timing change to faster keys or extrapolate it to a large store. Conversely, the large-save CPU profile puts 47% cumulative in map lookups in stock versus 21% after selection; DEFLATE is still material.

The abandoned scratch-through-slice variant allocated on the heap; the selected inline struct never puts its stack bytes behind the spill slice. A separate small visited array improved some wide controls but was unstable on raw terminals. Exact sizing reduced memory more than the chosen reserve on zero-heavy values, but took a second map pass, increasing cost in five matched compressible cohorts. A separate first-byte cutoff isolates 29–33% further speed over split-only sorting on normally distributed over-cap selection, with largely neutral or noisier forced-collision controls.

## Qualification and handoff

The [selected patch](patches/selected.patch) and [earlier-patch composition](patches/composed.patch) preserve persistent key, used-first ordering, float bits, compressed file bytes and all plan choices. Controls include 12 directed root/key cases, 768 randomized root walks, 15 exact file/digest controls including the priority-cap boundary, 8 higher-pressure prefix controls including ties, and actual close/reopen on DF24's mixed authority history. Reopening reused 18 modeled reads with five unchanged decisions. Policy tests use fresh processes and cover positive, zero and disabled GC and explicit environment precedence. Test receipts, focused Go and race tests, standalone builds, raw timings, independent patches and rejected alternatives are under this unit; see [reproduction](REPRODUCE.md).

No store layout, wire format, standard-library dependency, journal writes or serving-path durability changed. Cache files are byte-identical and thus see no retained storage reduction. A small real optimizer invocation is distinct from a large cache-save stress test. See [next investigations](NEXT.md) for stateful memo and policy interactions.
