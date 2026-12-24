# F57: archival economics and heterogeneous failure domains

Pin research/next d1a28c22c (DF164-DF167 integrated; engine ca04c184; fast and authority pass on 5eca37281 per DF167). Candidate =
pin + patches/0001 + 0002 (engine blob ea55ae26; zeros3.go +195 -37 lines, one new test file of 378 lines). Plan frozen in FROZEN.md (975c12aa) before
any held-out input was fetched. One 4-vCPU VM, one ext4 disk: domains are directories, so everything here is mechanism, bytes and
cost shape, never availability or multi-site protection.

**Verdict.** The gap is not the code but the media: protection sets (DF141/DF156) treat every domain alike, so a cheap
cold domain costs *more* than an all-warm one. Held out, the pin's 4 warm + 2 cold layout costs 1.11-1.56x the six-warm
storage-plus-check bill (1.20-3.10x with requests) because the online check re-reads every set file every 21 days, 62-95% of
set bytes die within 90 days of birth (pack rewrites), and every pass writes a generation root (1-2 KB) to every domain.
Adopt **0001** (a domain class `cold`: columns count toward every promise but are read only where the others cannot give k
proven columns of a slice row, and the online check leaves them to `protect check`) and **0002** (metadata generations stay
on the warm domains whenever those alone keep the promise). Measured candidate: 0.76-0.93x of all-warm (0.86-1.13x with
requests). Nothing is weakened: every promise, file format and old reader is unchanged; the price is +21-29% metadata bytes.

## Map at the pin (raw/dev, raw/ho: lab over real tag dates, maintenance runner, moved clock; code/life.py)
| history (keep) | set bytes dying <90 d | genroot files | cold billed/lived, sets: R2 IA / Glacier IR / Deep Archive |
|---|---|---|---|
| libuv 40 (all, 5) | 0.70, 0.90 | 2376, 2670 | 1.01-1.05 / 1.40-1.84 / 1.97-3.81 |
| redis 30 (all, 5) | 0.81, 0.95 | 768 | 1.18-1.88 / 2.00-5.29 / 2.94-8.88 |
| zstd 30, tmux 25 (held out) | 0.74 / 0.87 / 0.62 | 1524 / 2046 / 450 | in raw/ho/econ-ho.txt |
Generation roots bill 300-770x their lived byte-days on the Glacier classes (128 KB minimum, 40 KB per object, 90/180 days).

## Held-out results (FROZEN.md bars; raw/ho/score-ho.txt, 432 recoveries, strace-counted bytes per domain)
| bar | result |
|---|---|
| 1 every restore/repair exact (oracle SHA-256 per key + deep verify) | met: 432/432, every arm, up to two domains lost |
| 2 all warm present: cand <= 0.1 MB cold, pin >= 10x | met: cand 0.005-0.036 MB, pin 0.79-6.61 MB |
| 3 one warm lost: cand cold <= 0.7 of pin | met: restore 0.45-0.59, repair 0.49-0.56 |
| 4 two warm lost: cand <= pin | met: 0.66-0.98 of pin |
| 5 no class: same engine helper bytes as the pin | met in every scenario (per-domain bytes vary run to run in the pin itself) |
| 6 0002: no generation file in cold; cold files written <= 0.6x; metadata <= 1.35x | met: 0 files; 0.10-0.34x; 1.21-1.29x |
| 7 model: H-cold < H-pin every row; H-pin > all-warm in 2/3 rows | met: 12/12 and 12/12 |
| 8 wall within 1.25x; lifecycle CPU within 15% | wall missed in 2 of 36 cells (1.26x, 1.38x; the pin's own A/A p90 is 1.29x; 4 more interleaved repeats each: 0.99x, 1.00x); CPU met in clean reruns: -4% tmux, -1% zstd (raw/ho/time.txt) |
Settle-gate decision rule (G90 must beat 0001+0002 by 10% in half the rows): failed in every row, so G was not built.

## Economics (code/econ.py over measured lifetimes; prices.json versioned 2026-12-24; a MODEL, not an invoice)
| held-out history | pin, cold domains | candidate, measured | (with requests) |
|---|---|---|---|
| zstd all / zstd keep 5 | 1.11-1.43 / 1.11-1.56 | 0.76-0.89 / 0.82-0.93 | pin 1.20-3.10, cand 0.86-1.13 |
| tmux all / syn keep 2 (synthetic) | 1.11-1.43 / 1.15-1.45 | 0.80-0.92 / 0.77-0.93 | |
Columns: storage + checks as a multiple of six warm domains, over R2 Standard/IA (prices read 2026-12-24) and S3 Standard against
Glacier IR and Deep Archive (minimums read 2026-12-24; dollar tables did not render, so those rates are assumed and only ratios used).

## Rejected or bounded alternatives (each with a discriminating result)
- **Settle gate** (young packs 2+2 on warm, re-coded to 4+2 at T days): model over real lifetimes, worse than 0001+0002 in all
  held-out rows (G90 0.93-1.20 against 0.77-0.93); its request savings are nearly all metadata, which 0002 removes without re-coding.
- **Differentiated protection by retained roots**: the newest release alone names 100% of pack bytes in all six authentic stores
  (raw/ho/closure.txt; syn 50%). A stronger promise for some roots costs what it costs for all; per-root classes would need cohort
  packs, which F47 measured to double the worst case. Not built.
- **DF158 archive on cold media**: 1.05-1.45x pack bytes per copy (raw/dev/archive-dev.txt) against ~0.5x for two cold columns.
  It buys a different contract (decodable without ZeroS3, snapshots only, RPO of the export), not a cheaper equal one.
- **Offline or delayed media as a domain**: sets need every domain present at each sync (pin and candidate), so a cartridge
  mounted on demand cannot be a set domain; it fits archive cartridges (IDEAS.md). Copies (k=1) cost 3.0x against 1.5x (DF141).
- **LRC/LESS/Clay**: not built. Cost here is churn, checks and minimum billing, not repair bandwidth; with n = k+m = 6 and RS
  already exact (F47, DF141), a new code would not change the measured terms.

## Using it
`zeros3 protect init -store S -k 4 -m 2 -domain D0 ... -domain D3 -cold-domain C0 -cold-domain C1`; restore with
`-cold-domain` for those directories. Reports add `cold_bytes_read`; `status` adds `cold_domains`; the online check reports
`cold_set_files_left_to_protect_check`, and `protect check` (run at the operator's cold period) reads everything. Replay:
`git am patches/*.patch` on d1a28c22c gives engine blob ea55ae26. Tests: raw/tests.txt (6 new tests; DF141/156/157/159 suites and a
race run pass). Integration still needs the source map, `rgProducerSource` and the DF gates, which this audit did not run. F53's patch 0001 also edits the protection coder (kernels, not `row`): merge by hand.

## Limits
Domains are directories of one disk; strace counts file reads (page cache), not device bytes or spin-ups. Lab passes run at most
every 5 lab days (a server's hourly passes write more roots, so 0002 matters more there). Stores are 2-17 MB; request costs per GB
scale with pack size. Timings are small (0.2-3 s). perf-book: the named `chapters` branch does not exist; chapter 2 of `main` was
read for A/A and interleaving. The archive sizes ran beside the first zstd lifecycles: their bytes stand, their times do not, and bar 8's CPU comes from clean reruns.
