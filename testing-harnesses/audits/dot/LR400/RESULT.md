# LR400: chronology does not improve this shortlist

Keep incumbent coverage-first ranking; no historical slot or production changes. Integrated DF65/66 097a411. Literature and hypothesis in PLAN.md.

Used 24 natural latest-release TAR slices across jq, nginx and curl (eight per family), previous releases, current same-family peers and earlier unrelated peers. The test uses ZeroS3's region index, matcher, framed encoder and frame decoder. Logical same-position hints, known-history reserve, half-coverage guard, label-permutation, A/A, zlib independent fallback and wider candidate-union controls. Every candidate inspected was decoded back to identical target bytes.

- Fixed budget one: reserving a known historical base **increased jq envelope bytes 13.45%** (three of eight worsened), unchanged nginx and curl. The coverage guard did not repair the loss. The modeled 64 KiB base-page p95 total fell only 23→22 on jq, insufficient to recommend the storage cost. These are frame dependencies, not network reads.
- Fixed budgets two and four: known-history, guarded, same-position and stock selected exactly the same byte totals for all families. One wrong-cohort reserve at budget one was decisively worse on all three, and budget two recovered almost all of it.
- The bounded candidate-union oracle at budget one improved only one curl slice (145 B, 0.12% of the curl total), already matched by the stock budget-two control. Wider verification did not uncover a credible chronology gain on this corpus.
- Unlike the inline-backup population studied by Cross-Backup First, this graph already exposes high-coverage current and older candidates. A fixed chronological bonus discards potentially useful same-generation neighbors. Long-retention expiry, a different application-specific lineage signal, or a fallback when an index truly cannot see earlier history can still justify separate experiments. No production closure, heap, or sparse service-latency claim from this shadow run.
