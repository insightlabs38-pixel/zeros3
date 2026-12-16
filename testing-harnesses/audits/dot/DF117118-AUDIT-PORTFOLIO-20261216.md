# DF117/118 audit portfolio, 2026-12-16
Frozen source owner: ad28b485ba392d39b0d001ebfde469ff54dc1ed3
(engine b63eed58c66386e6246ed503663f5459e3a4c486). Audit artifacts only,
not an integrated owner tree. Each clean patch has its own producer stamp;
don't stack them by applying the generated stamp hunks multiple times.

| Candidate | Evidence | Where not to extrapolate |
|---|---|---|
| [MA4406 remote age bounds](ma4406/README.md) | Real bundles, exact young/mixed/old selection. [MA4418](ma4418/README.md) actual carry and deep reopen; [MA4424](ma4424/README.md) process cuts before retry. [MA4402](ma4402/README.md) counts 20→0/7–9 stat calls. | All-old needed all 20; no distant backend timing, billing, or power-loss claim. |
| [MA4412 authority refold](ma4412/README.md) | [MA4404](ma4404/README.md) 53 records, 384 aliases, masks exact and 21 authentic signed reads; local full mark allocation 9.30→2.95 MB. | Chain-only little benefit; [MA4410](ma4410/README.md) shows large sparse tables reverse a whole clear; one KiB cap. |
| [MA4380 SQLite composed scopes](ma4380/README.md) | 140 exact signed results and 6,450 ordinary/race node windows, one stamp. | No claim about all database file layouts or HTTP latency. |
| [MA4390 standalone SQLite roster](ma4390/README.md) | 44.9 MB real fixture, tiny local read allocation −49–59%; exact signed wide control. | Allocation not read bytes; repeated/nested windows stay stock. |
| [MA4382 active pack usage](ma4382/README.md) | Real sealed packs plus held-out reachability, exact report and reads. | Masked physically retired slots, not billed savings or actual compaction. |
| [MA4386 native-reuse accounting](ma4386/README.md) | Cold and already-present signed sessions exact; isolated duplicate accounting 241,056→120,528 B. | No transfer/whole-session speed claim. |

[MA4416](ma4416/README.md) proves quiet, append and policy-change class
equality on real stored packs; [MA4422](ma4422/README.md) is the sealed clean
qualification. [MA4420](ma4420/README.md) prices preordering alone;
[MA4426](ma4426/README.md) and [MA4428](ma4428/PLAN.md) test actual packs.

[MA4452](ma4452/README.md) is the single-stamp placement combination; standalone controls remain independent.

Not selected: [MA4388](ma4388/README.md) scratch-map tiny/oversize reversal;
[MA4408](ma4408/README.md) grouping expansion hurts sparse and singleton
rosters; [LR1054](lr1054/README.md) tier-mask DAG model is not an observer
replacement; [LR1056](lr1056/README.md) expiry needs a proven closed cohort.
Recovery: [153-path overlay](recovery-pack-audit/overlay-20261216-2157.md);
choose only incomplete native stage IDs.
