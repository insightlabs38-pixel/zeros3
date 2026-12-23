# DF104 deferred history append overlay economics
**Disposition:** strong architectural reference, not native integration. Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Actual native persisted histories, 24 distinct keys at depths 8/64/256 following ordinary checkpoint/consolidation/reopen, then 1 and 8 actual native appended versions. Capture exact persisted row payload, generation string table and native appended suffix. Reference validates the entire existing encoded base using the existing exact framing scan before retaining a private copy of base bytes and a separate suffix. On demand materialize through the native full decoder and append the exact suffix, compare every field and version sequence with native actual history. A copied base is deliberately charged; generation ownership is assumed protected in this reference rather than changing native namespace state. Native store reopens and exact actual final history/deep verification passes.

Three interleaved pairs per case; 2048 simulated first touches of real native rows, materialize on 0/10/50/100% of cases.

| depth, suffix1 | demand | median wall ms stock/ref | allocated MB stock/ref |
|---|---:|---:|---:|
| 8 | 0% | 5.8/1.1 | 5.90/1.59 |
| 64 | 0% | 44.1/11.1 | 47.45/12.60 |
| 64 | 10% | 51.5/18.3 | 47.45/17.46 |
| 64 | 50% | 50.8/36.6 | 47.45/36.88 |
| 256 | 0% | 152.4/38.5 | 190.84/50.35 |
| 256 | 10% | 177.5/66.8 | 190.84/69.92 |
| 256 | 50% | 166.2/134.3 | 190.84/148.00 |
| 256 | 100% | 169.5/201.3 | 190.84/241.19 |

At suffix8 and depth256, zero-demand wall169→35ms and allocated190.84→50.46MB, 10%152→57ms; full demand170→198ms and allocation grows25–26%. Zero-demand allocations count shrinks from 2.101 million to 4096 in 2048 cases. These are actual native decoder/validator calls on actual persisted histories but not measured server restart latency. Some host outliers retained. All exact native logical comparisons and post-reopen proofs passed.

[Research precedents](literature.md) link FASTER/CPR and 2026 cross-layer log work. To native-integrate, a deferred base/suffix must participate in replay and foreground batch preparation, exact historical lookups and pruning, graph capture, generation pin lifetimes, freeze/failed-swap merge, spill and checkpoint writing. The existing histMut/histFrozen are typed full-list overlays; a tagged immutable row representation or fully owned replay-tail path would require precise handling of all these boundaries. Materializing every deferred base immediately at open completion removes the benefit. Avoid unbounded retained encoded rows, reference-only checkpoint trust, skipping base validation or making full-list-heavy workloads slower. Preserve candidate code, choose scope using real read/maintenance rate and end-to-end replay trace. No persisted format change or native patch yet.

Reproduce with exact owner plus both Go test files, Go1.27, GOMAXPROCS=2: `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_history226_test.go -run '^TestBacklogHistory226Deferred$' -v`. Build/panel passed.
