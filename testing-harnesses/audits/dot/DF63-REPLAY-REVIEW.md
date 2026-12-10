# DF63 replay and open review map

- [MA768 compact UUID stack patch](MA768/RESULT.md): reviewable on exact DF63, six focused race passes, no format changes.
- [MA765 grouped validation-only copy avoidance](MA765/RESULT.md): held; gain was specific to the regrouped 32-record lane.
- [MA770 native consolidation curve](MA770/RESULT.md): diagnostics only. Distinct rows and retained history versions are not interchangeable costs.
- [LR369](LR369/RESULT.md) and [LR370](LR370/RESULT.md): read/recovery locality and mutable metadata controls, with explicit distinction from the external systems.
- [MA772](MA772/RESULT.md), [MA773](MA773/RESULT.md), and [MA774](MA774/RESULT.md): no checkpoint-open candidate. Low allocation count did not change GC frequency or hit end-to-end retention gates.
