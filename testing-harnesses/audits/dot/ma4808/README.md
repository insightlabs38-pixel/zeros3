# MA4808: bounded native-restore mapping, experimental

Pinned DF123/124 owner. Current signed legacy and paged DF121
native batch restore, snapshot reads, differing partial replies,
mid-restore deletion and exact conflicts passed normally/race.
The direct native trace also preserved mapping error order,
unknown outcomes, the retained suffix after partial progress,
and first clean refusal. On the synthetic million-row initial
refusal the actual candidate mapper was called 64 times, not a
million. The comparison is mapping geometry, not end-to-end
heap or latency. Fork is deliberately unchanged.

The first race compile exhausted compiler scratch before an
executable existed. Verified ordinary lane reused exactly;
the missing race executable/lane then passed with checked
artifacts after recovery. No clean production stamp or default.
