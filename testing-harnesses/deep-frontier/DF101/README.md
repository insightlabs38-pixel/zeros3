# DF101: physical storage economics, lifetime placement, authority-piece packing, reclamation

Baseline research/next 5e63f63e. Evidence: raw/ (lab harness code/zeros3_df101lab_test.go.txt, tag df101lab;
DF85 lab arms code/life.sh). Pair 4 with DF102 (compression internals; none touched here).

**Change: live loose chunks join packs online (D82-I2, maintPackLoose).** Authority record pieces
(authWritePieces) and other small loose CAS files cost a 4 KiB block and a shard dir each: auth20k held 154 MB
allocated for 2.7 MB of content in chunks/, and each pass spent ~47% of its CPU on loose stats.
- In a reclaiming pass (GC+Repack, sound reachability), quiet live loose files are packed in mtime order
  through the ordinary stagePackWithin/publishPack path (validated pack, exact per-record index). Each file is
  read through casRead (SHA-256 checked), so corrupt or missing content stays loose. The loose copy goes only
  when the locator holds the record (and, if packed by an earlier pass, its packed copy re-reads verified), so
  a stale or missing index fails closed: the loose copy stays.
- Priced on DF83/DF85 terms: gain = st_blocks bytes - packed bytes - segPackCost share, admitted at
  >= 0.25 x allocation and once gain x quiet time pays the DF85 rent (8 MiB x 1 h x 0.25). Fresh churn
  stays loose (rent rule; LooseDue wakes the runner). Packed-format stores only (G1); format unchanged.
- The loose copy is removed only after the swap, the G2 drain and under the reader lease (DFSCQ's
  block-reuse rule), up to MaxDeletes per pass, and only beside a hot packed copy (a loose file is the hot
  copy of a warm- or cold-packed chunk). Old binaries read and maintain the result (raw/old-binary-compat.txt).
- auth20k A/B/A/A, 3 rounds of fresh processes (raw/ab-auth20k.tsv; A/A spread in brackets): steady pass CPU
  40 ms (146-163), wall 33 ms (98-116); after restart 60 ms (160-181); restart pass 639 ms (805-948); deep
  verify 1.58 s (2.19-2.41); allocation 64 MB (211). Paid once: +1.1 s CPU in the first pass, and ~2.2 s of
  wall over the DF92 rmdir passes that clear the ~17.5k emptied shard dirs.
- auth100k, one A/B/A/A round (raw/ab-auth100k.tsv): steady pass CPU 627 ms (944-1317), after restart 479 ms
  (680-903), restart pass 4.25 s (4.54-5.04), verify 9.1 s (9.8-13.0), allocation 308 MB (817). Paid once:
  +7 s CPU, and ~14 s of rmdir wall over the next ~32 passes (~65k shard dirs at 2048 per pass).
- Foreground GET while passes run (raw/fg-auth20k.tsv, A/B/A/B): p50 unchanged. p99 is 3.2-4.1 ms during the
  one packing pass (pin's first pass 0.30-0.33 ms) and 0.33-0.51 ms in the rmdir passes (0.25-0.28); max
  unchanged at 17-22 ms.

**D75-F: txn-unit footprint (raw/txn-attr-matrix.txt). No change.** The whole split-vs-txn excess
(1 KiB c1 +21%, c16 +9.5%; 4 KiB +3..6.5%; 16 KiB +1%; text 0) is dead ZTXN units. For 4 KiB c4: 409 units =
153,217 payload + 6,544 hdr + 21,268 index = 181,029 B of the 181,099 B measured. They sit in 83-99%-live raw
packs below the 25% raw admission and 50% MaxLivePercent. At 512 B (units >= 25%) the default repack drops them.
- Forcing them out with max-live 100 costs 4.3-24 B written per B freed (LFS u = 0.81+).
- Rejected: a unit file (breaks the one-barrier commit); hole punching (sub-block units, covered by the body
  hash); unindexed units (break contiguity validation); seal-by-copy (data written twice, what DFSCQ's log
  bypass avoids, 1.9x).

**D44-I1: duplicated digest framing. Resolved by DF52** (packhdr2 is the default at creation). Residual on
/usr/include (8,625 records, raw/framing-usr-include.txt): 16 B header + 52 B index = 587 KB, 5.6% of the
pack and 5.3% of the store. The digest is stored once. Not rebuilt.

**Lifetime placement (DF85). Not adopted.** Engine arm code/carryclass.patch.txt splits carried records into
current-version and history-only packs (SepBIT GC-write grouping; ingest classes would break group commit).
- Zipf traces (raw/lifetime-frontier.txt): at equal device writes it lands on the MaxLivePercent frontier
  (-0.9..+1.7% byte-hours) with 1.9-2.4x maintenance packs.
- Held-out git trace (10,899 real versions, raw/lifetime-git.tsv): -1.8..-7.4% byte-hours at -0.5..+5.7%
  writes, still 2x packs. The simulator (code/lifesim.py) had predicted fewer writes. The engine re-carries
  half-size current packs (records copied +21-24%).
- MaxLivePercent as the Pareto dimension: on Zipf, 50->75 gives +7..8% writes for -10.5% byte-hours and 75->90
  +18% for -5% (knee at 75). On the git trace all three are within 3%. The default stays 50 (DF85).
- Merge fan-in 16 vs 8 (raw/fanin.tsv): -1.4..-2.9% writes, +0.5% byte-hours, 2-3x packs left. Not warranted.

**Tests.** zeros3_df101_test.go covers packing, rent timing, corrupt loose files, the drop after deferral,
the hot-copy rule (warm pack: kept; fails without it), concurrent GET/PUT, the piece lifecycle with snapshots/prune, 6 kill cuts, and the control-off path. They pass
native and ZEROS3_G1_RETIRE_ALL=1, with affected DF20..DF93, B4/B9/B10 and FB05 (raw/regression-*.txt).
Targeted race on the new path: raw/race-targeted.txt.

**Integration (DF102_READY 4cb8a997, candidate 583085f6).** Reviewed the actual diff: pdEncoder keeps the fixed block
on a byte tie (stored lengths unchanged; fixedBias is zero outside tests, which never pool a biased encoder) plus
zeros3_df102_test.go; lab code under DF102/code is tagged. Merge 3d2b48fc on research/df101-102-integration: conflicts
only in generated text (source map re-derived from the baseline map; rgProducerSource regenerated, producer sums equal
DF102's). TestDF101DF102Combined: every small DEFLATE/preset record of a loose-packed pack carries the DF102 encoder's
choice exactly. Qualification on the frozen tree, each lane once (raw/integration-*): fast 2044/292/2, combined affected regression
347/46/0, authority strict retire-all 2257/282/1 and native 109/11/0, no unexpected skip. The failures,
TestDF92LooseInventoryConcurrentPublish (fast, authority; the known load flake) and TestDF100PagedPublishWriters
(fast; it damages a page chosen by map order, which may belong to the first tree only), are pre-existing: interleaved
4-way isolation, baseline vs integrated, 102/480 vs 94/480 and 11/240 vs 5/240 (raw/integration-isolation.txt).
No lane rerun.
