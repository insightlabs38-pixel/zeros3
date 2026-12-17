# DF121: namespace fork and snapshot restore as ordered server-side batches
Baseline research/next 4b7e0994 (DF119_DF120_INTEGRATED). Odd integrator; DF122 (offline repack) integrated here.
Starting point: audit F41 (ordered commit with an epoch-scoped completion table; alias forks modelled only).

## Cost map (pin, measured)
Same-store fork (replicate with DestMustBeAbsent) and snapshot restore: 4 requests per key (describe source and
destination, negotiate, commit). 0 ms profile: HTTP syscalls ~44%, commit 17%, journal ~10%, signing ~10%.

## Change (zeros3.go; new endpoint, no format change)
- `POST /_zeros3/v3/namespace` (advertised in discovery as `namespace_batch` + `namespace_batch_epoch`) takes up
  to 512 entries of one fork or restore in listing order. Per entry the server does what the four requests do:
  the same descriptor reads, chunk verification, SHA-256/MD5 and manifest, and derives the precondition the
  per-entry client derives (planReplication, prepareRestoreEntry: expect-absent, expected ETag, idempotent for an
  unknown identity, IfUnchanged skip, known-different conflict). Entries commit as root-commit groups: checked
  in order under the namespace lock, visible together after one journal barrier, so readers see listing-order
  prefixes and every entry publishes after the previous one. A failed check fails that entry alone.
- Restore keeps DF100's witness: the snapshot is checked before each group; once unreadable, every later entry
  gets the per-entry answer (NoSuchSnapshot). A deletion lands between groups, not between entries.
- Retries (RIFL-like): run token + sequence + attempt, per-epoch in-memory table (256 runs). A lost reply is
  replayed, never re-run; another epoch (restart) or a forgotten run answers CommitOutcomeUnknown, which the
  client reports per entry ("namespace batch outcome unknown") and does not retry. A peer without the endpoint, or
  one that refuses before admitting, gets the per-entry path for the rest. 256 MiB of object bytes per request.
- Used only when source and destination are one store reached with one identity and nothing else applies
  (no -authority, no native batch). `nsBatchWidth = 0` is the per-entry path. ADR-POL-01 holds: a rerun over an
  equivalent destination publishes a new version unless IfUnchanged.

## Measured (held-out CPython stdlib 3.11→3.12 HO-A, 3.12→3.13 HO-B; 3 rotated rounds pin/cand/pin-A/A)
Lifecycle lab code/zeros3_f41life_test.go.txt via code/ab.sh, raw/ho-*.txt, code/score.py. Medians:

| phase (keys) | 0 ms pin → cand | 5 ms pin → cand | 20 ms pin → cand (600) |
|---|---|---|---|
| fork (1210 / 1248) | 1001 / 1054 → 63 / 72 ms | 27214 / 28147 → 133 / 136 ms | 50062 → 179 ms |
| restore S1 (1290 / 1210) | 531 / 556 → 67 / 65 ms | 7842 / 7311 → 148 / 135 ms | 12985 → 218 ms |
| restore S1 rerun | 575 / 564 → 71 / 62 ms | 7834 / 7276 → 149 / 136 ms | 12931 → 217 ms |
| fork via snapshot S2 | 553 / 581 → 59 / 63 ms | 7318 / 7688 → 131 / 137 ms | 13015 → 217 ms |
(HO-A / HO-B.) Requests per key 4.00 → 0.01; every arm left the same state digest per phase; A/A 0.93–1.09;
delete+prune and reopen unchanged. Metadata per fork key 504 → 377 B: one publication unit per group, not per key
(30-key fork: 30 units → 1). Synthetic 2000×4 KiB at 0 ms: fork 1555 → 64 ms, restore 784 → 64 ms.

## Structural sharing (alias forks): not adopted
F41 modelled an alias/overlay fork against a 0.32–1.15 ms/key materialized fork: break-even 1,000–3,800 reads
per untouched key. The batched fork costs 0.05–0.06 ms/key at 0 ms (0.11 at 5 ms, 0.30 at 20 ms) and 377 B;
an alias adds ~0.2 µs per read of an untouched key (measured lookup), so it wins only below ~250–1,500 reads per
key (modelled), and it still needs an
alias journal record, GC roots and prune rules for pinned origin versions, a split path and a migration fence.
Materializing keeps independent namespaces, per-key history and retained roots exactly as they are.

## Tests (focused; normal and ZEROS3_G1_RETIRE_ALL=1)
- zeros3_df121_test.go: fork differential vs the per-entry path (inline, 3 MiB, shared chunks, empty, odd keys,
  equivalent/different/metadata-only/unknown-identity destinations; widths 1/7/128; rerun; IfUnchanged; prefixes;
  byte budget), restore differential over DF100's four rounds incl. snapshot deletion, concurrent writers at the
  commit point, lost/never-sent replies, restart epoch, SlowDown, old peer fallback, duplicate/epoch protocol,
  crash before/after a group with verify -deep, snapshot decodes per batch.
- DF100's harness and two FB02 session tests now pin `nsBatchWidth = 0`: they assert per-entry mechanics
  (decode counts, deletion after the fifth ack), which DF121's tests cover for batches.
- `-run` over every test that forks or restores (Fork|Restore|Namespace|Snapshot and named callers): ok in both
  lanes, except TestAuthorityRevertRestoresCDC and TestAuthorityBaseRetentionAfterNamespacePruning under
  retire-all, which fail identically at the pin.

## Integration with DF122 (research/df121-122-integration)
- No textual conflict: DF122 changes only the offline `repack` carry (exclusive store lock); DF121 changes the
  online fork/restore publication path. Neither touches roots, reachability, gc or formats of the other. Source map
  regenerated with DF106 tocshift.py against 4b7e0994, rgProducerSource with TestDF45ProducerIdentity.
- TestDF121*, TestDF122*, TestDF100*, TestFB02_Snapshot* on the combined tree: ok (DF122 also under retire-all).
- validate.sh fast failed TestDF64SpanDescriptor (an extra open: the pack dictionary the old repack gate cached);
  test-only fix, then validate.sh authority PASS on be5d0d3c. Receipt: raw/qualification.txt.

## Thin spots
- The completion table is memory only: after a restart an in-flight batch's entries are "outcome unknown"
  though they committed once (tested); the caller reruns. Cross-store forks and restores stay per-entry.
- The batched path settles a fork's destination observation earlier (read ahead up to 128 entries before the
  group commits): a concurrent writer in that window fails the entry as one between describe and commit does.
- Shaped loopback RTT (client-side sleep), one host, 4 CPUs; not a real network.
