# DF125: consolidation, competitive frontier, whole-system improvement
Baseline research/next f6020da0 (DF123/DF124). Reconciled pin (baseline + dot's work) 41060620, engine blob 1a7b1804.
Labels: **df124** = baseline, **recon** = reconciled pin, **final** = this batch. All figures are measured on one host
(4 vCPU, 15 GiB, ext4, Go 1.27.5), loopback, nothing else running, unless marked otherwise. MB = 10^6 bytes.

## 1. Disposition of dot's consolidation (audit/dot 0991411e, 25 parts)
- Replayed on a clean baseline: tree and engine equal to dot's receipt. All 25 units reviewed and kept as 25 commits.
- One DF121 defect they exposed is fixed: a resumed create-only entry that finds its own content at commit is done, not a
  conflict. Two load-dependent test premises (FB08, DF80) made exact; no assertion weakened.
- Audit ideas F36-F45: F37 and F41's repairs had landed (DF120/DF121). F45 patch 01 (materialized chunks in compressed
  packs) had never landed and is adopted here. F40 lifetime ordering, F42/F43, the F44 codec and F45's exact zlib
  re-encoder are not adopted: their own evidence is negative or narrow.

## 2. Native changes (zeros3.go; tests zeros3_df125_test.go)
1. One default COPY locality (32) in place of three: a third of the trial encodes, equal objective and bytes (dev).
2. Online slices analyse first, solve once under a doubling budget, price with exact cuts and hinted searches; plans equal.
3. Small plan-cache entries share segments and superseded drafts go; recent sibling version directories join a slice
   (append-only `pkg/vN/` layout, dev: authoritative 59.0 -> 41.6 MB).
4. Whole reads of 1 MiB and more overlap reconstruction, digest and sending. The integrity contract is unchanged.
5. Chunks written when a delta returns to CDC, or for a container's stream, go into compressed packs (were raw for good).
6. Online slices use half the processors.
7. Maintenance prices block-filling loose chunks by compression, samples in proportion to the candidates, and an idle store
   wakes when loose files fall due. The lost wake-up is a DF101 defect: it could wait up to 24 h.

## 3. Results
**Lifecycle, held-out corpus** (7 families, 12 epochs of release, retire and overwrite; 470 MB live at epoch 7, 204 MB at the
end; online maintenance; store right after convergence; raw/panel-hold/life*.jsonl). Ranges cover repeats.

| at the end | df124 | recon | final (4th freeze) | RustFS 1.1.0 | versitygw 1.12.0 |
|---|---|---|---|---|---|
| total on disk, MB | 113.2-113.5 | 113.0-113.4 | **88.8-89.7** | 238.2 | 222.7 |
| of it authoritative / plan cache, MB | 78 / 35 | 78-79 / 35 | 79-80 / 10 | - | - |
| total at epoch 7, MB | 200-201 | 200-201 | **155** | 502 | 489 |
| maintenance CPU, s | 334-387 | 343-447 | **193-196** | none | none |
| maintenance writes, MB | 352-359 | 344-352 | **167-170** | - | - |
| peak RSS, MB | 1520-1628 | 1532-1673 | 1012-1031 | 311 | 57 |

CPU depends on when the host ran: in the same session recon took 447 s and final 193-196 (-57%). After a quiet period the
totals are 111 (df124, recon) and 88-89 MB (final). Authoritative bytes did not improve here (+1-2%): the gain is
the disposable plan cache and the work. Dev corpus: authoritative 46.8 (recon) vs 43.2-44.2, maintenance CPU 183 vs 108-110 s.

**Backup tools, same histories** (raw/panel-hold/backup.jsonl; repository MB after prune, epoch 7 / end): restic 0.20 201 / 96,
borg 1.4.5 189 / 91, kopia 0.23.1 209 / 207, `tar | zstd -3 --long` 134 / 75, `-19 --long` 117 / 68. ZeroS3 final 155 / 89.
**Whole-tree zstd is smaller than ZeroS3**; it has no random access, dedup across archives or online update, and -19
costs 119 CPU-s per epoch. borg and restic end within 2-8% of ZeroS3. All restores were exact.

**Serving, held-out** (raw/panel-hold/serve.jsonl): small GET/HEAD/range 3-10x RustFS and versitygw, LIST 1000 about 10x versitygw
and 65x RustFS, 4K PUT 1.6-5x. versitygw is ahead on 1 MiB GET (2200 vs 1711-1738/s), 1 MiB PUT (481 vs 347-373/s) and
slightly on 16 MiB. final equals df124 within run-to-run noise (LIST was 20% lower here, 8% higher
in the dedicated check serve-list-check.jsonl); no serving gain is claimed.

**Foreground during maintenance** (64K GET p99, epochs 0-3): df124 3-13 ms, final 2.0-5.6 ms. One final epoch had a 70 ms
16K PUT p99 (others 3-6 ms); not explained.

**Whole release reads**: end, cold p99 86-114 ms vs recon 138-197 (RustFS 31, versitygw 12). At epoch 7 final is **worse**: 271-353
ms vs 145-244. reads-cross.txt: on the same store the final reader is 10-20% faster; the final planner stored one 11 MB
ELF version as a slower delta. p99 of 48 objects is that one object.

**Bundle restore into a new store** (raw/panel-hold/restore.jsonl): df124 and recon stay at 446 MB for a 178 MB bundle; final reaches 208 MB
130 s after the restore for 5.8 CPU-s. Export, import and deep verify take the same time on all three (move.jsonl).

**Long-term, DF20 history, 99 MB live at the end** (raw/panel-dev/long-term.jsonl; total MB / maintenance CPU s): DF28 64.7 / 282, DF54 69.8 / 155,
df124 43.6 / 120, final (2nd freeze) 41.3 / 75.

## 4. What these numbers do not say
- The engine was frozen five times. Freeze 1 -> 2 fixed change 5 before the holdout was run. The holdout itself showed the
  interference (change 6, tuned on dev only) and supplied the store that showed change 7, so **the foreground and restore cells
  are not independent held-out confirmation**. Life was repeated on freeze 4. Backup, serving, LIST and long-term cells
  are from freeze 2, foreground from freeze 3; later changes touch maintenance only. Freeze 5
  (section 8; published binary sha256 3dd42dc3, measured freeze 4 cc766f77) alters only passes of a few ms and was not remeasured.
- Contracts differ. RustFS and versitygw (posix) do no compression or dedup here. restic, borg and kopia encrypt and keep snapshots,
  not an S3 namespace; the zstd arms are archives. One host and few repeats: differences under about 10% are not claims.

## 5. Remaining disadvantages
Whole reads of deltas (3-15x plain-file p99); 1-16 MiB GET/PUT per-byte cost against versitygw; about 1 GB peak RSS and
minutes of CPU for optimization that plain stores do not spend; an imported store is 2.5x its bundle until an ordinary write raises its format and the rent falls due (DF90 contract, kept).

## 6. Rejected, with evidence (dev)
GOGC 50 (RSS -12%, CPU +12%); localities 64 and 128; 2-3 candidates; deeper prefetch; columnar plan entries; a different
rent rule; raising the store format on import (breaks a tested DF90 guarantee).

## 7. Recommendations (IDEAS.md), ranked
1. A bounded content index shared by slices. 2. Whole reads of deep deltas, with whole-read cost weighted per object. 3. Base
choice that knows retirement. 4. The 1-16 MiB ingest and read path.

## 8. Validation: both final gates FAILED on one test each, corrected and rechecked in a targeted way (raw/gate)
- `validate.sh fast` on 07fb9f4f: 2171 pass, 292 skip, 1 fail (TestDF125PlanSegments). A defect of this batch: a complete optimizer
  pass of a few ms deleted the plan-cache segment it had just written (disposable state, never data). Fixed (freeze 5); the
  test now forces the case and fails on the old engine. The plan-cache, optimizer and DF125 suites pass in both modes. Fast was not rerun.
- `validate.sh authority` on 32305cb8 (final engine blob ced17be5): 2429 pass, 282 skip, 1 fail (TestDF107ZipSeekFeature), and the
  native lane 114 pass, 11 skip, 0 fail. The test relied on the old localities to get a delta over a ZIP. The new plan has none in
  retire-all mode and is 3.5-5% smaller (objective -12%, whole reads +1-2.5%). The test now asks for the old localities; no
  assertion changed; TestDF107* pass in both modes on the same engine. **The gate was not rerun, so there is no clean full run.**
- An authority run on 07fb9f4f was stopped at 45 tests, 0 failures, when the fast failure showed the engine had to change.

## 9. Provenance
13 commits first pushed to `research/df125` carried a wrong author email. History was not rewritten: they stay on that branch's
first-parent side only, and `research/next` receives the clean line. Pins and hashes: code/corpora.tsv, code/comparators.tsv.
