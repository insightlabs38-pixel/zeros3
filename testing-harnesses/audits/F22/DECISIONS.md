# Decisions

## Decision table

| Mechanism | Actual benefit | Complete costs | Conditions | Evidence | Alternatives | Disposition |
|---|---|---|---|---|---|---|
| P1: presized active segment (fallocate to roll target, fdatasync, zero tail cut at seal, clean close, recovery) | Holdout: -12.9% block bytes per PUT at one writer, -5.7% at 16; flushes equal; zero mismatches | Open segment st_size is 32 MiB; up to 32 MiB allocated per open store; one adapted test (invariant change, F22-013); one empty quarantine file per crash recovery; latency rule H5 failed on the frozen test | Small objects (< 1 MiB) through the segment layer, ext4; kill-safe in tests; power loss not tested | F22-002, F22-013; raw/holdout, raw/dev, raw/latency, raw/tests | DF48 as is; I002 (also presize the journal); one barrier (I001) | DEEPEN (not INTEGRATE_CANDIDATE under the frozen rule) |
| Presize `visibility.log` as well (I002) | Control: -39% bytes vs -20% for segment only, at 1 KiB | Journal zero-tail recovery semantics unaudited | As P1 | Control only (raw/barrier) | P1 alone | DEEPEN (coordinate with DF40/DF52 owners) |
| One barrier per group: combined checksummed WAL (I001) | Control: -50% bytes, -50% flushes, -48% p50 at 1 KiB; -32% bytes at 9 KB mean records | Format change; commit frames must checksum the records they publish; separate visibility compaction | Calibrated control (H7 PASS), not the engine | F22-003, BARRIERS.md | P1, I002 | HOLD (DF52 input; F22 changes no format) |
| Prezero + sync_file_range (I004) | One flush instead of two | +12% bytes at 9 KB records once zeroing is charged; redefines the segment barrier for every consumer that acknowledges on it | Fully pre-written files only | F22-003, BARRIERS.md | Combined WAL | REJECT |
| Chunk-granular range verification | Would cut 19.5x read amplification at 4 KiB ranges | Integrity metadata and trust-model change | Range-heavy workloads | F22-004 | Smaller chunks for range-heavy objects | HOLD (DF52, trust owner) |
| Handle caches for GET and repack | Fewer opens (2,001 per 2,000 GETs; 876 for 2 packs) | DF49 territory | DF49 active | F22-005, F22-006 | - | HOLD (recheck on DF49 close) |
| Manifest cache for range requests | About 16 KB fewer preads per range request | Cache memory and invalidation | Large objects, many ranges | F22-007 | Page cache | HOLD |
| Remove staged-pack verification re-reads | 1.0x rchar saved | Loses DF47's verify-before-publish | - | F22-008 | - | REJECT (kept by design) |
| Cache statfs / skip the failed chunks stat | Syscalls only | - | - | F22-010 | - | REJECT (negligible) |

## D1. P1 is DEEPEN, not INTEGRATE_CANDIDATE

HOLDOUT.md maps H1-H6 PASS to INTEGRATE_CANDIDATE, an H1 failure to HOLD and an H6 failure to REJECT.
The holdout passed H1-H4 and H6 and failed H5 (B p50 0.975 ms vs A 0.846 ms, limit 1.05x). The rule does
not name that outcome. F22 reports it and does not repair it: P1 is not an integration candidate on
this evidence. The bytes claim (H1-H3), the barrier claim (H4) and exactness (H6) hold on unseen data.

The latency failure looks like lane noise rather than a P1 cost, but that reading is post hoc: arm C runs
A's code path in B's binary and measured 0.986 ms; per-rep p50 within one arm spans 0.76-0.87 (A) and
0.86-1.03 (B) ms on 1.5-2 s lanes; exploratory lanes after the holdout (8,000 PUTs, 5 rotated reps) put
B at 0.757 ms vs A 0.793 ms. The next step is a re-frozen latency lane of adequate length on a fresh
holdout corpus, with arms built identically (A was built with -trimpath, B without).

## D2. DF52 coordination

F22 changes no on-disk format. P1 leaves every file's final bytes identical after a clean close (store
composition equal across arms within 50 B on the holdout) and keeps both barriers. Everything that
needs a format change (one barrier, sub-chunk integrity, checkpointed visibility) is passed to DF52 or
F24 as measurements and bounds (BARRIERS.md, HANDOFF.tsv), not as patches.

## D3. Gap to production for P1

- Owner review of `patches/F22-P1-test-model-p1c.diff` and the invariant change (F22-013).
- Full root suite NOT RUN; F22 ran a 193-test selection (segment, journal, recovery, crash, multipart,
  maintenance, backup) in both modes, a targeted race selection, vet and a standalone build.
- Power-loss durability NOT RUN (process kills only).
- Applies cleanly to DF49's active tip 41bd40c9; not built or tested there.
- Allocation: up to 32 MiB per open store while a segment is open; fallocate failure falls back to append
  (tested with an ENOSPC seam).

## D4. Scope

Offline maintenance only; online maintenance interference, network staging and slow devices go to F23;
fault classes, power-loss replay and open/replay at scale go to F24. The Dot audit was not read or used.
