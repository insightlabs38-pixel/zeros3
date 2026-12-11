# DF69/70: serving and replay audit index

Closed read-only baseline `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. Engine Git blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, SHA-256 `e23656a27154fa6fe44ba87f953754e567f9440e00e7cc94a202492ba33ee2e6`. The DF69/70 close records independent integration and released leases. Nothing written to that branch by this campaign.

- [MA1147](../MA1147/RESULT.md) and [MA1150](../MA1150/RESULT.md) are historical certified patch artifacts, not new baseline runs. Keep the former on DF67/68 and the latter after exact MA1125.
- [MA1152](../MA1152/RESULT.md) newest root portfolio qualified normal/race including new-source DF69 replay and DF70 prefetch. Standalone zero-fuzz patch, unchanged producer keys; no performance/deployment claim. 
- [MA1153](../MA1153/STATUS.md) newest typed and trailer metadata port: exact signed and replay tests passed; held on DF70 cache miss accounting. [MA1156](../MA1156/PLAN.md) compares pristine versus trial in isolation.
- [MA1154](../MA1154/STATUS.md) evaluated lazy prefetch-worker channel and single request-local piece index; hold both after small standalone allocation changes and the existing DF70 counter gate. 
- [MA1155](../MA1155/PLAN.md) screens legacy JSON replay allocation after DF69 while leaving compact binary paths untouched. No claim of whole-store improvement without subsequent native replay.
- [LR433](../LR433/RESULT.md) is a hold on adaptive cache sharing for that workload; per-phase reset is too expensive and preserving warm state did not beat the best fixed share. Do not pool cross-version results.

## Counter check and ongoing guards

- [MA1156](../MA1156/RESULT.md) reproduced the original counter mismatch in pristine DF69/70. [MA1161](../MA1161/RESULT.md) is an **independent** same-source zero-fuzz correction, unchanged producer keys. [MA1158](../MA1158/RESULT.md) passed repeated ordinary/race; [MA1159](../MA1159/RESULT.md) separates work metrics from corrected counters in signed warm/cold replay. The combined [MA1162](../MA1162/PLAN.md) port is still qualifying and is not a patch to stack over MA1161.
- [MA1160](../MA1160/RESULT.md) crossed key lengths and record counts and selected the payload guard for its legacy-only allocation win. [MA1163](../MA1163/PLAN.md) asks whether a clean shared parser keeps that result. [LR434](../LR434/RESULT.md) shows synthetic feedback clock sensitivity; [LR435](../LR435/PLAN.md) is the actual live-cache follow-up.

**Qualified latest optional metadata bundle:** [MA1162](../MA1162/RESULT.md) passes full normal/race gates with MA1161 accounting and unchanged producer keys. This is one combined patch against the pinned base, not an add-on to standalone MA1161 or historical MA1153. MA1152 remains the independent root-serving portfolio.

## Exact replay and live feedback follow-up

- [MA1164](../MA1164/RESULT.md) exact legacy JSON replay and shared scanner on the same pinned source; leave binary format and producer keys alone. Independent of the serving portfolios.
- [MA1165](../MA1165/RESULT.md) tests accounting without the second lookup. [LR435](../LR435/RESULT.md) measured higher 4 MiB CPU in one test; [MA1166](../MA1166/RESULT.md) completed 27,648 exact signed responses with non-reproducing CPU direction. No throughput or default recommendation.
- Storage follow-through: [LR436](../LR436/RESULT.md) prefix controls, [LR437](../LR437/RESULT.md) three-center diagnostic, [LR438](../LR438/PLAN.md) holdout underway. Distinguish engine pack bytes from physical device I/O.
