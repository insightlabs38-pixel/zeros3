# DF69/70: serving and replay audit index

Closed read-only baseline `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. Engine Git blob `a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`, SHA-256 `e23656a27154fa6fe44ba87f953754e567f9440e00e7cc94a202492ba33ee2e6`. The DF69/70 close records independent integration and released leases. Nothing written to that branch by this campaign.

- [MA1147](../MA1147/RESULT.md) and [MA1150](../MA1150/RESULT.md) are historical certified patch artifacts, not new baseline runs. Keep the former on DF67/68 and the latter after exact MA1125.
- [MA1152](../MA1152/RESULT.md) newest root portfolio qualified normal/race including new-source DF69 replay and DF70 prefetch. Standalone zero-fuzz patch, unchanged producer keys; no performance/deployment claim. 
- [MA1153](../MA1153/STATUS.md) newest typed and trailer metadata port: exact signed and replay tests passed; held on DF70 cache miss accounting. [MA1156](../MA1156/PLAN.md) compares pristine versus trial in isolation.
- [MA1154](../MA1154/STATUS.md) evaluated lazy prefetch-worker channel and single request-local piece index; hold both after small standalone allocation changes and the existing DF70 counter gate. 
- [MA1155](../MA1155/PLAN.md) screens legacy JSON replay allocation after DF69 while leaving compact binary paths untouched. No claim of whole-store improvement without subsequent native replay.
- [LR433](../LR433/RESULT.md) is a hold on adaptive cache sharing for that workload; per-phase reset is too expensive and preserving warm state did not beat the best fixed share. Do not pool cross-version results.