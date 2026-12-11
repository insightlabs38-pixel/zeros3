# DF73 · Journal representation and writer consolidation

**Baseline:** `research/next` 7f46a23d9 (DF71_DF72_INTEGRATED). **Candidate:** see STATE.md. Host: 4 vCPU Firecracker guest,
SHA-NI, no CPU PMU; Go 1.27.0. All A/B rows are interleaved rounds on this host with an A/A copy of the base arm.

## Budget (raw/budget.txt: one op stream per workload, written by every writer mode; 1 fsync per commit in all modes)
- Frame = 24 B header/CRC + payload. J2 adds exactly 128 B per group (begin 64 + footer 64, one group per commit): for a
  tiny PUT J2-binary journals 256 B/op vs 128 B for J1-compact, J2-JSON 466 B. J2 saves no fsync, cannot be sealed, and
  was larger in every workload (put, overwrite, delete, prune, mixed): J2-binary +47 to +100% and J2-JSON +85 to +264% journal
  bytes vs J1-compact (DF40). F27 R2 holds at this pin.
- JSON DELETE v2 was 418 B/frame vs 129 B for a compact PUT: 76% of the journal in a delete-heavy run, ≈12% of replay (DF69).
- Roots spell the content type as text; the S3 default `application/octet-stream` costs 25 B per root (2 roots on overwrite).

## Literature → design
- LevelDB log: 7 B CRC-per-fragment records and block resync skip damage — fine for a cache, not for an authoritative namespace
  (a skipped block loses acknowledged writes). The 24 B v1 frame header (sequence, type, length, CRC) stays: it is what lets
  replay prove order and refuse gaps. LevelDB's own note ("no packing of tiny records… fixable by a new record type") is the
  lever taken: new payload types, not a new framing.
- SQLite WAL: a cumulative checksum per frame gives prefix identity at 8 B/frame but is still verified by reading the whole
  prefix; commit boundaries come from commit frames. J2 pays 128 B/commit for a SHA-256 chain that is likewise verified by
  rescanning from 0. A prefix identity need not be stored per append at all: the checkpoint and the seal descriptor already
  carry verified SHA-256 block hashes of the journal prefix (16 MiB blocks). Book §9.1: splitting one serial hash chain into
  independent block chains is what makes that proof parallel; a per-group chain is a loop-carried dependency.

## Changes (zeros3.go §6, §7, §7e, §15)
1. **Compact generation 2** for v1 journals of new stores: `ZJP2` (PUT) and `ZJD1` (DELETE) on one root codec v2 =
   the ZJP1 root plus the ZMF4 identity forms (`manifestContentTypes` index, multipart ETag as MD5 + count; DF71 primitives,
   no new codec). Canonical (text forms refused where a compact form exists); every unusual shape falls back to JSON.
   Fence `journalcompact2`, raised durably before the first frame; new stores record `journal_compact: compact2`.
   `ZEROS3_JOURNAL_COMPACT=put` creates the DF40 profile; existing stores keep their writer (DF71 precedent).
2. **J1 journal cursor** (`zeros3 journal cursor` on v1 stores): `format: j1`, digest = SHA-256 over the prefix block hashes,
   epoch = first frame digest; no per-append bytes. Whole blocks come from the verified seal descriptor and adopted checkpoint;
   a previous cursor is checked by a frame scan from the nearest verified boundary (segment start, sealed end, checkpoint) and
   its partial block. Same refusals as J2 (lineage, ahead/rollback, in-frame offset, substituted prefix). J2 cursors unchanged.
3. **F27 P4** adopted and generalized: a sealed J2 group (footer digest verifies) holding an unknown record type, frame
   version or flags refuses (`unknown-record-type` / `invalid-sealed-group`); a torn one still opens.
4. **Deferred seal verification** (D69-S, reframed): an open hashes every segment in the background while it adopts the
   checkpoint and replays the unsealed suffix; every sealed read waits for the verdict; every exit joins it before any change
   (tail quarantine, truncate, watermark) and a sealed-history refusal keeps its precedence, so outcomes equal the serial order.

## Results
- Journal bytes (raw/budget.txt, gen 2 vs DF40 compact): tiny PUT 128→118 B/op, overwrite 232→189, delete-heavy 274→132
  (DELETE frame 418→144 B), mixed 230→198. 40k-op DF69 fixture 6.83→5.34 MB (−22%). After sealing (DEFLATE) the gain
  shrinks: sealed history −1% (tiny PUT) … −12% (delete-heavy); whole store −2.5 to −31% before sealing.
- Replay/open (raw/final-replay-ab.txt, 8 rounds, 40k-op fixture without checkpoint): replay 49.3→39.4 ms **0.80×**
  (A/A 0.99), open 0.91–0.92× (A/A 1.03); allocs −7.7%. The new build on a base store: 0.98–1.03× (unchanged paths). DELETE decode fell from
  ≈12% to 4.6% of replay; the rest is PUT root text materialization (30%) and namespace apply (24%, DF77 scope).
- Sealed store, checkpointed open (raw/sealed-ckpt-ab.txt, same store both arms): 19.6→15.4 ms **0.805×** (A/A 0.999);
  verify alone 3–4 ms. Full replay of a sealed store unchanged (0.98×): it is inflate-bound (37% CPU) and the separate verify
  pass is ≈2% there, so a fused one-pass verifier was not built (rejected: seal fault semantics for ≤2%).
- Cursor (raw/cursor.txt, same 40k ops): tail J1 48 ms (no checkpoint) / 17.6 ms (sealed + checkpoint) vs J2 99 ms;
  validating the previous boundary J1 +4 ms unsealed vs J2 +27 ms. Inside sealed history J1 scans its segment (61 ms here).

## Rejected or not pursued (evidence)
- Fused seal proof + replay in one pass: ≤2% of a full sealed open (above); the checkpoint path, where verify mattered, is
  served better by overlap. Smaller v1 frame header (LevelDB-style 7 B): breaks every reader for ≈10% of a compact frame.
- Compact prune frame: JSON costs 45.7 B per pruned version but one frame per prune pass (68.5 KB for 1500 versions);
  maintenance-rate, not commit-rate. Content-type table for ZJP1 in place: would reinterpret an existing payload, so it
  went into the new generation instead. Avoiding UUID/ETag text at replay needs a namespace entry change (DF77 scope).

## Writers after DF73
New v1 stores: gen 2. Kept: ZJP1 writer (DF40-profile and existing stores), JSON writer (`=off`, pre-DF40 stores, legacy copy),
J2 writer (existing J2 stores and explicit `ZEROS3_JOURNAL_FORMAT=j2`; it is still the only base of the research multipart
features, IDEAS D73-M). All readers kept. No store is upgraded silently; no migration tool was added.

## Compatibility and tests
- Independent review fix: a shared reader that reread FORMAT.json treated the reread itself as permission, so it applied
  unfenced compact frames the owner refuses (pre-existing for ZJP1, copied into ZJP2/ZJD1). The fence is now checked after
  the reread for all three; `TestDF73CompactDeleteRequiresFence` and `TestDF73SharedOpenRefusesUnfencedZJP1` cover it.
- raw/compat-older-build.txt: the DF71/72 build opens a fresh gen-2 store and writes JSON; after the fence it refuses by name
  (`journalcompact2`) with every file byte-identical; the final build reopens, verifies and validates its j1 cursor. DF40-profile
  stores stay openable by the old build. Pre-feature builds already refuse new stores (packhdr2, manifestbin4).
- `zeros3_df73_test.go`: ZJD1/ZJP2 round trip vs JSON and ZJP1, canonical refusals, goldens, damage/truncation equivalence,
  fuzz targets (`FuzzDF73BinDeleteDecode`, `FuzzDF73BinPut2Decode`); live vs replay (full, checkpoint, shared) per profile;
  unfenced frames refused without change; shared open racing the fence; j1 cursor contract incl. seal/checkpoint reuse and
  substitution; deferred-verify refusal before change. Updated: DF40 (oracle features; CompactFrames pins the DF40 profile),
  DF41 (either fence), FB10/FB15/DF40 helpers (`journalIsBinPut`, ZJD1). `zeros3_f27_j2_test.go` (P4).
- Focused families (journal, replay, checkpoint, FB01/04/05/09/10/15, compact, history, prune, version, recover, namespace,
  shared, consolidation, DF40/41/45/69/71/73, F27, seal, legacy, projection, cursor, FBJ2): 391 pass, 39 env skips, 0 fail
  after regenerating `rgProducerSource` (producer kind sums unchanged) (raw/qual-focused-summary.txt). `-race` on DF73,
  DF40 seal/compact, FB01/DF41 shared, F27: pass (raw/race.txt). Source/test maps regenerated and checked.

## Reproduce
`ZEROS3_DF73_BUDGET=1 go test -run TestDF73Budget -v .`; fixtures `ZEROS3_DF69_STORE=d ZEROS3_DF69_N=40000 go test -run TestDF69Build .`,
`zeros3 journal seal -store d`, `ZEROS3_DF73_CKPT=d go test -run TestDF73Checkpoint .`; benches `DF69(Replay|Open)$`,
`DF73SealVerify`, `DF73Cursor` interleaved with an A/A arm (raw/ab.sh).

## Integration (DF73 + DF74; recovered by the DF75 odd owner after the DF73 lease expired)
- Merged DF73_READY d30d13511 and DF74_READY a365a933f; source map and `rgProducerSource` regenerated from the combined
  source. Interaction taken: sealed journal blocks decode with the DF74 inflater (`inflateSealBlockInto`, exact length, CRC;
  differential vs compress/flate in `zeros3_df7374_test.go`; IDEAS D73-S closed).
- Review fix: new stores are fenced by `journalcompact2`, so the DF52/DF61 old-build tests that build legacy stores pin
  `ZEROS3_JOURNAL_COMPACT=put` (as DF71 pinned `zmf2`); the 15 old-binary tests pass.
- Combined vs 7f46a23d9, one host, interleaved, A/A arm (raw/integration/combined-summary.txt): 40k-op open 0.76–0.85×,
  replay 0.90×; sealed store full open 0.72–0.82× (DF73 alone 0.98×: the DF74 inflater on sealed blocks); 16 KiB GET neutral.
- Validation (raw/integration/validation.txt, authority-summary.txt): `validate.sh fast` 3 failures = the two old-build
  tests above (fixed) + TestBulkReplicate_ThroughStandardReverseProxy (proxy EOF; 50/50 isolated passes); affected-subsystem
  regression 569 pass / 78 skip / 0 fail; `validate.sh authority` PASS (2088 + 271 skip; native 109 + 11 skip; strict).
