# MA1699 | Block staging removes history-step growth cost

Re-test the pinned DF77/78 native 1,536-current / 6,144-history fixture after MA1695's adverse whole-CPU signal. All arms already use direct current-root projection. Compare the original history extraction, direct append, and 512-row staging with a single final flatten after exact decoding. Both normal Go GC and an isolated bounded disabled-GC control are measured. All 48 exact GC reports and 96 signed survivors match.

| Normal Go GC | Cumulative allocation | Whole median CPU | Median history phase |
|---|---:|---:|---:|
| Original history | 17,511,832 B | 40.16 ms | 6.49 ms |
| Direct append | 16,488,176 B | 40.70 ms | 5.78 ms |
| Block staged | 14,850,952 B | 32.38 ms | 3.17 ms |

The normal-GC result cuts allocated bytes 15%, whole CPU about 19%, and history phase about half against the clearly defined current-only control. The disabled-GC arm also shows lower allocation and shorter whole wall. This supports qualifying the bounded staging, not the original direct append. MA1701 independently checks ordered tails, empty history, overlay and exact observed/unobserved live proof. No history policy or format change.
