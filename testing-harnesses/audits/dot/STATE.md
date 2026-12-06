# ZeroS3 Dot research state

- MA114 ACTIVE. Owner token: 9486883123ea46d0ac5d4ac18b5fdbbf. Heartbeat: 2026-12-06T03:34:42Z. Lease: 45 minutes.
- Closed DF42_PARTIAL cc44a306319c09426a898e357ee615a8e99308fa through MA113 exact capacity. SHA-256 2d73ea4efbaaf4a0784bc7f3b82fd0e64e05506e8b23bb09acb738d8b5845799. DF43 5bdec2d4a4900359cfff3c84bb6c7bc43f936a28 is frozen candidate qualification, not adopted.
- Audit pinned DF42 lines 136861–137840 for CLR parse, physical body order and layout. Reproduce authentic read transcripts and all 174 native wire receipts, isolate variants before preferring any change.
- Publish only audit/dot.
- Exact parser replay on 13 releases, 247 physical reads and 494 injected conventional read failures/short reads. All 13 real body orders are monotone; shuffled body controls and 3,600 synthetic order/alias controls match the reference. Additional 104 genuine-input order/alias collector replays preserve read and work receipts, plus 39 mark variants match output. Timing and integrated native oracle pending.
- Integrated candidate 203a861986bb67fbd8174fd283af2a4a9059200e373297622fa4eb5e40a49cd7 reproduced all 174/174 native output receipts. Exact set checks (793,600 cases) isolate the high allocation from reference membership. With monotone validation, Newtonsoft's validation falls from 1.04 MB allocation and 32,732 allocations to zero; whole encode saves 2.35 MB and 72,087 allocations. Standalone and integration qualification in progress.
