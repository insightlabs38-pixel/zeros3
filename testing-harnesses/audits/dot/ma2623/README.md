# MA2623: qualify native sync with a single first-offset map

Use only the one-table/unchanged-hint arm from MA2617. An
entry at byte zero still counts as a true hit, so use lookup
presence, not the offset value. Keep old structure, plan order,
negotiation and upload checks. Native large repeat, mixed
directory, mutation and shared fallback tests qualify the
interaction against the sealed correctness bundle.

Five focused and five race groups passed. The signed 65 MiB
retry still delivered zero duplicate chunks, the original
scan/fallback mutation stayed isolated, and directory
accounting was exact. Keep the stock capacity hint; the
actual savings reported in MA2617 are plan-level allocation,
not claimed end-to-end speed. This patch is additive to
the sealed MA2615 source.
