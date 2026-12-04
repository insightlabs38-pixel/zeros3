# ZeroS3 Dot research state

- Status: ACTIVE LR17, bounded exact digest inventories.
- Run LR17/18b7cc59f7fce419, opened 2026-12-04T10:40:45+00:00, expires 2026-12-04T11:25:45+00:00. Last completed: MA27 5f67ccec2b14422ea286000111cc159122d8c3a2.
- Qualified DF33 0905867a182544959692acbef8fc6bce9179aab8; close 9fc385045f5b954d3e990c5c774d210deb470823. Verify any newer active refs separately.
- Next: compare recent partition/sort/aggregation/dedup literature, measure exact full-digest native planning under cardinality and locality shifts. MA28 afterwards.
- Publish only to audit/dot via established connector identity.
- Checkpoint: nine browser papers reviewed; full-digest exactness over six shapes and seven input sizes. One-million-row in-place radix cut measured planning sort time 57–67% with the same bytes; repeated-only run compaction reduced memory but unique-heavy allocated 5.5×. Native three-store and bounded scratch tests now running.
