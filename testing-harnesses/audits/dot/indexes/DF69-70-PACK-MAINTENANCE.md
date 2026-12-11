# DF69/70 pack maintenance audit index

Read-only integrated source `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
This is an audit handoff, not a change to the engine or defaults.

- **Sampling:** [LR436](../LR436/RESULT.md) reproduces order bias on actual fully live packs. [LR437](../LR437/RESULT.md) shows two synthetic corrections and one correction on actual source/release bytes. [LR438](../LR438/RESULT.md) falsifies a blanket fixed positional rule on multi-object boundaries. [LR439](../LR439/RESULT.md) shows highly variable decision accuracy at an honestly realized byte budget; simulation and native allocated space are different measures.
- **Index memory:** [MA1167](../MA1167/RESULT.md) isolated exact reused index parsing; [MA1169](../MA1169/RESULT.md) measured -8% allocations only in the denser 1 KiB native lane. CPU did not qualify.
- **Apply path:** [MA1168](../MA1168/RESULT.md) demonstrates bounded reuse of compressed probe bytes without removing any verification. [MA1170](../MA1170/RESULT.md) keeps pack IDs exact on whole release tar fixtures; narrow serial result, not a general or parallel recommendation. [MA1171](../MA1171/PLAN.md) adds independent budgets and release families.
- **Existing context policy:** [LR440](../LR440/PLAN.md) varies context size at fixed format and prices actual writes. [MA1172](../MA1172/PLAN.md) isolates scratch at unchanged stock selection. Both are in progress and independent of the probe result.

Follow-through: [LR441](../LR441/RESULT.md) prices incremental write bytes against allocated reclaim; [MA1171](../MA1171/RESULT.md) caps the serial encoding candidate at 256 KiB pending [MA1173](../MA1173/PLAN.md). [MA1172](../MA1172/RESULT.md) confirms sharply lower COVER scratch allocation with identical pack IDs; [MA1174](../MA1174/PLAN.md) is its independent candidate. [LR440](../LR440/RESULT.md) finds narrower 4 KiB context benefit only in one discovery workload. Do not select a size before [LR442](../LR442/PLAN.md); [LR443](../LR443/PLAN.md) is gated on an in-scope holdout result.
