# 215: bounded early exact dirty-key prefix compaction

**Accepted independent native patch**, successor to held 212. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay ad7db2e5270bd4a70b0cf9842d825fad80f44146.

D49-I4: the graph's namespace delta denotes changed key sets, and existing graph advance sorts and deduplicates them. Repeated updates can fill the log and force a full mark. Retain the distinct-key ceiling, exact last-key suppression, and original full rebuild on real overflow. A bounded one-time early repetition sample (16Ki entries or cap/16, minimum64) chooses exact sort/compact. Preserve the sorted exact prefix, using binary search to avoid regrowth; new keys remain logged. A late full-cap sample can still select exact compaction and requires headroom; otherwise stock overflow. Clear prefix lengths and early-probe state on every authentic graph capture or overflow. Sample never decides membership; exact string comparison only. No new authority, dropped distinct keys, loosened rotation, skipped native verification or changed destructive collection path.

Actual native exact graph marks versus independent full scan and manifest/chunk/UUID multiplicity oracle. In retained-history workload (2048 initial+4096 ordinary writes, hot1/16/128/2048, focused cap1024) hot1/16/128 delta and no lost keys, actual distinct-heavy overflowing falls back. Retaining all newly created history roots may make delta as costly as rebuild; one noisy hot1 mark 267ms versus stock17ms, so do not claim universal mark latency improvement.

At the actual default cap (standalone native log admission 600k events):
- hot1: 22.58MB stock→16 bytes retained allocations; 26.68→3.20ms.
- hot16: 22.58→1.20MB, 29.15→22.12ms; retained exact16 keys, early probe0.50ms, no late cap pause.
- hot4096: 22.58→1.20MB, 32.98→48.32ms (binary searches cost extra); retained4096 keys, early probe1.70ms, no late cap pause. Held212 repeatedly compacted and paused up to26ms.
- 600k unique: both overflow exactly; candidate early probe 86.7µs and cap call 19.6µs; no new increasing resource budget.

Genuine native low-net-change workload: 8192 existing root objects; two epochs of4096 updates across hot16 or128 keys with ordinary keep-last-two history prune. Stock full rebuilds after overflow; candidate retains precisely 32/256 table keys and advances by delta. Three interleaved confirmation pairs, all exact full native scan plus count oracle:

| Hot keys/epoch | Stock mark ms | Candidate ms | Stock alloc MB | Candidate alloc MB |
|---|---:|---:|---:|---:|
| 16 / 0 | 30.59 | 8.51 | 19.40 | 3.26 |
| 16 / 1 | 44.52 | 17.73 | 19.72 | 8.07 |
| 128 / 0 | 63.79 | 15.22 | 19.56 | 4.23 |
| 128 / 1 | 37.20 | 25.54 | 19.87 | 9.50 |

Real low-net-change mark benefit 1.45–4.19x with 52–83% allocation reduction. Distinguish this from retained-history controls, where extra changes still need exact processing. Both the three successive capture/reset test and concurrent four-writer mutation/mark capture test passed under race; subsequent graph states match full independent oracle. Producer identity and byte-exact replay. Native pack usage computation is exercised by mark; explicit count oracle covers root/chunk/manifest/UUID/lens, not a claim of full-suite or strict-retire qualification. No new persistent format or graph trust rule.

Reproduce on exact owner source + native.patch and supplied native fixture/helper, ordinary TestBacklogGraph212(RepeatedKeys|DefaultCap) and TestBacklogGraph215(CaptureReset|Pruned); focused race capture reset and concurrent capture. Preserve all original proof and rebuild conditions. Do not stack held212 with this replacement.
