# Sync and replication metadata audit handoff

Read-only integrated baseline: DF84/85, `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. This work only publishes to audit/dot.

1. **Preserve existing descriptors** ([MA2473 patch](ma2473/df84-85-sync-descriptor-plan.patch)). Remote replication and restore reuse ordered manifest rows instead of building local-offset rows just to recreate wire rows. Local sync still scans bytes and remembers first offsets, now using one membership map instead of two. Empty commits still encode an empty array. Existing authentication, conflict checks, transfer paths, checksums, and preconditions are unchanged. 11 focused signed checks and three races passed.
2. **Skip the unused roster for equivalent replicas** ([MA2474 incremental patch](ma2474/df84-85-sync-skip-roster.patch)). Apply only on top of the independent MA2473 patch. The existing IfUnchanged decision still governs: it reports the same ordered counts and issues no new network calls before returning. Six signed/dry-run checks passed, including empty and repeated-data cases.

[LR739](lr739/README.md) has the CMake archive holdout and method receipts: remote preparation 124.9→59.4 KB and 48.5–49.9→26.7 µs for 658 existing references; 131,072 disjoint references 37.72→23.39 MB. These are allocation/time changes in plan and wire-row preparation, not measured throughput gains. [MA2477](ma2477/README.md) and [MA2482](ma2482/README.md) preserve capacity-hint experiments with bad enough controls that neither should be a default.

Inspiration: [SkySync, FAST 2026](https://www.usenix.org/conference/fast26/presentation/zhang-zhihao) reuses existing storage metadata. ZeroS3 already uses existing digests; the change here avoids rebuilding rows and never substitutes a weaker digest or trusts a payload without the original checks.

3. **Exact larger commit JSON** ([MA2491 incremental patch](ma2491/df84-85-sync-large-exact-commit-rows.patch)). Apply on top of MA2473, independently of the skip-roster patch. The bounded formatter handles ordinary hex digest rows only; other inputs still use Go JSON. Actual signed 1,024-reference commit bytes, transfer accounting and destination bytes verified; five focused and two race tests. [MA2489](ma2489/README.md) measured 32,768-row formatting from 6.9–7.7 to 1.8 ms; [MA2497](ma2497/README.md) checks full signed loopback separately before any broader timing claim.

**One patch, optional:** [MA2496](ma2496/README.md) combines all three on the original integrated engine and passed eight focused and three race tests. Use its diff alone, or apply selected independent components in dependency order, not both.
