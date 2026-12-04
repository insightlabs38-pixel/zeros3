# ZeroS3 Dot research state

- Status: ACTIVE LR17, bounded exact digest inventories.
- Run LR17/18b7cc59f7fce419, opened 2026-12-04T10:40:45+00:00, expires 2026-12-04T11:25:45+00:00. Last completed: MA27 5f67ccec2b14422ea286000111cc159122d8c3a2.
- Qualified DF33 0905867a182544959692acbef8fc6bce9179aab8; close 9fc385045f5b954d3e990c5c774d210deb470823. Verify any newer active refs separately.
- Next: compare recent partition/sort/aggregation/dedup literature, measure exact full-digest native planning under cardinality and locality shifts. MA28 afterwards.
- Publish only to audit/dot via established connector identity.
- Checkpoint: nine browser papers reviewed; full-digest exactness over six shapes and seven input sizes. One-million-row in-place radix cut measured planning sort time 57–67% with the same bytes; repeated-only run compaction reduced memory but unique-heavy allocated 5.5×. Native three-store and bounded scratch tests now running.
- Second checkpoint: the guarded patch exactly reproduces full bundle bytes and plans at 667, 11,624 and 20,421 real occurrences but native timing signs are mixed. Disk-run compaction of one million streaming descriptors cut allocated bytes 93–96%, with one temporary file; the fastest resident radix remains faster on non-repetitive inputs. Recheck peak RSS, qualified binaries and >100K-native holdout before closing.
