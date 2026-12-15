# DF107: exact archive and compressed-stream reconstruction

**Baseline** research/next b82b981a (DF104/DF105 integrated). Host 4 vCPU, Go 1.27.0. Branch research/df107; DF106
contributes (research/df106), DF107 integrates. Oracle: every read compared byte for byte with the original file.

## Verdict

Exact gzip, ZIP and Zstd representations are now practical range sources. Native changes, no switches:

1. **ZIP entries restart inside DEFLATE entries** (F34's `dfSeek`, ported without lab switches; gzip and ZIP share
   it). New recipes store each multi-unit entry's unit bit offsets (segment type 4, recipe flag, store feature
   `zipseek`, raised before the first record; +0.07% d-wheel, +0.11% d-pywheel store bytes); legacy recipes learn
   offsets from completed replays (in the bounded read cache). Whole entries stay serial and check the index, so
   the store's proof covers it. d-wheel (ruff, one ~25 MB entry) 4 KiB: 3.6-5.7 s -> 11-16 ms (0.002-0.004x),
   1 MiB 0.05-0.06x, 4 concurrent readers 0.002-0.003x, whole 0.94-1.04x, peak RSS 0.66-0.70x.
   Learned-only (legacy store) matches on warm/fresh reads but not cold: cold 4 KiB p99 0.80x and cold 1 MiB 0.27x
   vs 0.03x / 0.06x stored, so the stored index is the default and learning covers legacy recipes.
2. **Exact headers for long blocks of seekable DEFLATE streams.** A predicted dynamic header needs every token of
   its block, so a 4 KiB gzip range decoded 6.8 units (search 69% of CPU). Blocks over 64 KiB of plaintext now keep
   their exact header (readers unchanged). d-tgz (prettier): 4 KiB 0.48-0.55x, 1 byte 0.31-0.45x, repeated
   0.33-0.35x, concurrent 0.40-0.47x, whole 0.85-0.95x, CPU 0.5-0.9x, for **+0.70% store bytes** (headers do
   not deduplicate across versions; one file +0.21%). Single-file ruff sdist 0.50x for +0.03%.
3. **Replay rings sized to the stream.** The DEFLATE replay allocated and zeroed a 4 MiB ring per stream: 48% of
   d-pywheel whole-read CPU (2,700 small entries, 20 GB allocated per 8 MB read). A stream shorter than the ring is
   held whole (exact: it never wraps); ZIP encoding sizes its ring from the declared entry size (an understated
   entry stays raw). gzip streams under 4 MiB of plaintext gain too (h-tgz below).
4. **ZIP delta bases read by range.** The decoded-object cache is off by default, so each ranged read of a delta
   whose base is a ZIP representation rebuilt the whole archive. ZIP joins the range-capable base kinds.
   With 3 and 4, d-pywheel (final candidate, raw/score-dev-pywheel-final.tsv): 4 KiB p99 1.4 s -> 6-15 ms
   (0.005-0.009x, mean 0.007x, p50 0.32-0.54x), 1 MiB p99 0.04x, whole 0.41-0.45x (CPU 0.33x, allocation 20 GB
   -> 0.5 GB per read), 4 concurrent readers p99 0.002x, peak RSS 0.26-0.69x; +0.17% store bytes in all.
5. **Zstd restart model sized to the replayed span** (same hash width, identical chains): a restart of an 8 MiB
   window frame zeroed ~80 MiB. d-zst ranges 0.79-0.96x, peak RSS 0.65-0.92x, bytes and whole reads unchanged.
6. **Read model refit**: gzip restart 15 -> 7 ms, ZIP 3 -> 5 ms with a 128 KiB warm-up (it was priced as if a range
   did not replay the entry); plan-cache read tables are keyed by the price table.

## Held-out confirmation (final candidate; families chosen before any DF107 measurement)

h-wheel (ty 1.1-1.4, one rep per arm: the baseline arm takes 20 min), h-jar (guava 33.x), h-tgz (vite 7.x),
h-sdist (SQLAlchemy 2.0.40-43), h-zst (MSYS2 fd 10.x). Every read exact; every store verify -deep clean
(raw/score-holdout.tsv, raw/builds).

| family | bytes | 4 KiB p50 | 1 MiB | whole | other |
|---|---|---|---|---|---|
| h-wheel | +0.16% | 126 s -> 17 ms (cold, fresh, warm) | 0.06-0.14x | 0.98-0.99x | conc4 0.001-0.004x; learned-only cold 4 KiB 0.80x |
| h-jar | 0 (no multi-unit entry) | 0.35-0.42x | 0.21-0.24x | 0.25x (CPU 0.22x) | optimize CPU 0.48x, verify 0.26x, RSS 0.5-0.8x |
| h-tgz | 0 | 0.32-0.33x | 0.83-0.89x | 0.78-0.87x | 1 byte 0.29-0.33x, conc4 0.39-0.41x |
| h-sdist | +0.74% | 0.32-0.35x | 0.76-0.87x | 0.69-0.76x | repeated 0.19-0.43x |
| h-zst | 0 | control: the optimizer chose no representation (plain reads under 2 ms; drift both ways, whole cold 1.17x) |

h-wheel optimize CPU 862 -> 481 s (bytes read 56 -> 22 GB); other families within single-build noise.
Held-out Zstd replay is therefore not confirmed; dev d-zst is its only evidence.

## Measured negatives and limits

* Zstd range cost is the model's state dependency, not setup: `advance` (indexing up to the reach) is 60-70% of a
  restart. Explicit sequences cut 4 KiB 59 -> 1.75 ms for +34% unit bytes; capping rank-coded reach (format-
  compatible) gives a bytes-for-latency frontier (raw/micro-zst.txt, IDEAS), not a Pareto default.
* Not adopted from F34: parallel whole-entry pieces (1.6x regression), token memo (memory), U4/U8/U32 unit spacing;
  recorded match hints: F34's bound (complete hints ~ token stream, doubling the store) is not reachable cheaply,
  and with long-block headers the remaining range cost is one or two unit decodes (search over 128 KiB warm-up).
* Optimize CPU per build: 1.04-1.11x of baseline in single builds (F34's identical-build spread is 1.27x).
* Dev families: d-wheel (ruff 0.9.2-0.9.5), d-pywheel (Django 6.1.1-6.1.4), d-tgz (prettier 3.9.8-3.10.0), d-zst
  (zstd 1.5.4-1.5.7 source .tar.zst; archive.archlinux.org reset every download). Dev rows of 1, 2 and 5 were measured on candidate 57dce3ec6
  (before 3, 4 and 6); d-pywheel was re-measured on the final candidate, and the other dev stores are
  byte-identical under it (raw/builds/*.b2.txt).

## Integration

Merged with DF106_READY (52f2bf7d: delta frame operations sized once; long uncoded frames executed in place) on
research/df106-107-integration; the only conflicts were generated sections (regenerated). DF107's delta-over-ZIP
range test runs on DF106's frame execution. Tested SHA d259cf504: validate.sh fast PASS, validate.sh authority PASS
(both lanes strict, 0 failing; raw/qualification.txt).

## Method

Stores: `code/build.sh` (PUT four versions, strong policy optimize, online maintenance, offline compact, exact
read-back, verify -deep). Reads: `code/read.sh`/`plan1.sh` (classes r1 r4k r64k r1m edge rep near seq whole conc4;
passes cold/warm/fresh; arms interleaved A B L L B A; A baseline, B candidate store, L candidate reader on the
baseline store). `code/score.py` gives median ratios; S is the A/A log spread. Lab files are `.go.txt` (copy into a
worktree as `*_test.go`, build with `-tags df107lab`). Micro-profiles: `code/zeros3_df107prof_test.go.txt` with
`code/lab-knobs.patch` (lab-only knobs). Evidence: raw/score-dev.tsv, raw/reads, raw/builds, raw/micro-*.txt.
