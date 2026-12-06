# MA114: CLR geometry and transient allocations

**EFFECTIVE for allocation.** Prefer the tested integrated patch against the MA113 capacity source. It changes neither the persistent representation nor the data, order or count of CLR ReaderAt requests in the instrumented lanes. The clearest effect is native allocation, not a reliable whole-operation speed claim.

| Native operation | Base → preferred allocated bytes | Allocation count |
|---|---:|---:|
| Newtonsoft 13.0.4 encode | 33,357,968 → 31,005,981 | 155,809 → 83,722 |
| System.Text.Json 10.0.4 encode | 33,653,168 → 31,434,792 | 151,661 → 85,862 |
| Immutable 10.0.4 encode | 14,880,773 → 14,060,048 | 57,022 → 35,358 |
| Newtonsoft 13.0.4 decode | 22,576,024 → 21,869,349 | 102,558 → 69,736 |
| System.Text.Json 10.0.4 decode | 22,894,285 → 22,244,984 | 100,232 → 70,440 |

- **Parser geometry:** bounded cleared read scratch, copied names once, exact section/stream reservations, and one clipped slab for table columns. Newtonsoft parse 10,192→6,504 B and 154→15 allocations. Layout alone accounts for 2,944 B; the name-only change saves 48 B without a consistent CPU win.
- **Body ordering:** every ordinary image of the 18 checked was monotone. Validation skips the temporary stable permutation and map only on that lane. Collector starts map-free independently and lazily reconstructs the earliest physical owner on first inversion. Reverse-order, alias and late-fallback controls preserve exact read order, result and work budgets. On two real images with reversed or shuffled rows, forced map fallback cost only 192 extra allocated bytes per collector call; no fallback timing claim.
- **Token table membership:** fixed-set masks replace the short-lived slices used per token. Newtonsoft body validation went from 1,039,928 B/32,732 allocations to 336,944 B/49 with membership alone, then to no timed allocations with the monotone validator. The isolated median was 1,378→368 µs; stock A/A was 1,323 µs.
- **Signature marking:** reuse small caller-owned scratch without changing the parser's count and validity rules. Newtonsoft's isolated pass went from 324,794 B/6,492 allocations to 15,338 B/5. Packing the conflict bits alone had no stable time win and was not retained in the preferred source.
- **Wire and controls:** 174/174 native cells, 793,600 token membership comparisons, 342 ordinary parse reads and 684 fault/short-read comparisons plus 65 scratch boundary controls under race, 3,600 body geometry comparisons, 288 collector controls and 72 signature-mark comparisons. Scoped qualification is in raw. Neither a full-repository nor a signed GET performance campaign is claimed.

Five pinned rotating repeats with stock A/A produced variable whole CPU results: on Newtonsoft preferred encode was 0.96× and decode 0.91× stock, but decode A/A was itself 0.91×. Preserve the allocation evidence and the isolated attribution (stock allocation profiling attributes 99.72% of allocations in that process to token-table lists); do not extrapolate a whole-store latency improvement. [Reproduce](REPRODUCE.md) or inspect [stage](raw/stage-summary.tsv), [isolated body](raw/body-confirm.tsv) and [native](raw/native-confirm.tsv) samples.
