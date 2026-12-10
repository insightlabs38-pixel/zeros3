# DF63 Parquet verified range review
- [MA859 standalone patch](MA859/RESULT.md) removes the repeated native partial-range metadata parse; it does not cache or change format, resource/validation policy, whole or reachability paths.
- [MA857](MA857/RESULT.md) records initially mixed narrow timing and holds an independent presizing change. [MA858](MA858/RESULT.md) confirms the targeted benefit on 3,458-segment valid fixtures and retains the Zstd frame-budget guard. [LR387](LR387/RESULT.md) reviews primary literature around metadata parsing without changing physical storage.
- [MA854 short-only stream sizing](MA854/RESULT.md) is separate. If composing the two, keep only one freshly regenerated engine stamp, check per-kind identity and rerun combined receipts.

- [MA863](MA863/RESULT.md) adds separately qualified leaf expansion and includes the directly reusable range+expansion stack. The surviving source verified after an actual shared-leaf prune and reclaim. [MA860](MA860/RESULT.md) held whole replay; [MA861](MA861/RESULT.md) held an alternate noncopying input parser.
