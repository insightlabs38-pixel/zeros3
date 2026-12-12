# DF77/78 audit checkpoint: maintenance and reconstruction

All candidates use 6f3505b4ce112793e6ea6245bd2485b0f8933416 (engine 4eda202b6796f965c3d532772ecff10648ae3a61), read-only. Published artifacts live under audit/dot, outside engine code. Each candidate with its own producer stamp is a standalone patch; combine source changes and regenerate the stamp rather than stacking conflicting stamps.

| Result | Next use |
|---|---|
| [MA1708](MA1708/) guarded GC/LIST portfolio | Full patch or zero-fuzz incremental from MA1697; guard sparse history |
| [MA1707](MA1707/) and [MA1710](MA1710/) | Independent binary tier status/locality and offload-planning patches |
| [LR559](LR559/) and [LR560](LR560/) | Shared read-only observation is confirmed; no cache across mutations. Evaluate where a real combined caller exists. |
| [MA1714](MA1714/) | Reject unaffordable reconstruction probe families before starting their reads |
| [MA1715](MA1715/) and [MA1716](MA1716/) | Exact faster pricing and format-aware geometry are independent. Compare real signed read geometry before changing placement decisions. |
| [LR561](LR561/) and [LR558](LR558/) | Retention/pack placement effects depend on workload; count re-ingest and actual host writes, don't select consolidation or learned lifetime defaults. |

Keep upstream, main, and the Duet audit branch unchanged. Continue from the current branch plus test receipts; do not rerun completed stages because execution paused.
