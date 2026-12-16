# LR1090: query-visible Vortex leaf boundaries do not eliminate append churn alone
HTTP single-column probes locate the actual leaf for 16 representative fields across each LR1086 release. Each remote projection is Arrow-equal to the local file. Compare full leaf SHA-256, range offsets and the byte prefix relative to the individual field start, not the shared file offset.

A 128-cell one-field edit preserves 15/16 full sampled leaves, while the scattered four-cell edits preserve none with unchanged leaf boundaries. An append preserves none of the 16 full sampled leaves or original boundaries, but 184,320 of 200,632 sampled base bytes are exact per-leaf prefixes. Future exact representations should compare sub-leaf stable prefixes plus small residual blocks, not just one authenticated member per apparent field. No parse/format implementation, physical-byte win or production recommendation.

The probes are on real Vortex writer bytes over loopback HTTP, not inferred from file layout. Use pinned LR1080 wheel environment and regenerated, hash-checked LR1086 inputs.
