# DF29 · Native codec and reconstruction performance

**Verdict: DF29_EFFECTIVE** (scope and limits below). LZRC itself is already at C liblzma parity on this
host, so the coder's per-symbol speed has little headroom: the byte-identical encoder work gives 1.10x.
The gains come from the paths around it. Independent LZRC blocks now decode in parallel (2.1-3.5x lower
per-record latency, same CPU), and delta frames can be LZRC-coded (fenced envelope v4). The served frame
cache no longer re-decodes base frames. Final engine `zeros3.go` sha256 `85753ff5…`, tested at `c30620a`.
[Method](METHOD.md) · [Frozen rule](FROZEN.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Engine changes (all default on research/next)

| change | evidence |
|---|---|
| **LZRC encoder, byte-identical.** Generation-tagged hash heads replace the per-block head restore; length prices come from one pass over each tree; the parse writes only the node fields it changes. | Every stream digest is identical on 15 objects. Encode time is 1.10x faster overall, per object 1.01-1.32x ([codec-ab](raw/codec-ab.txt)). Mutation test: `TestDF29EncoderBlocksIndependent` fails if blocks leak state. |
| **Parallel block decode.** The blocks of one LZRC record are decoded by the caller plus any free helper. At most GOMAXPROCS helpers run per process, and a busy server falls back to serial decode. A failing record reports its first bad block, as before. | 256 KiB records (the CDC maximum), p50: yq 7.7→2.5 ms, TypeScript 4.6→1.6, model weights 14.4→4.1, SQLite 7.1→2.5. Total CPU is unchanged ([block-decode](raw/block-decode.jsonl)). |
| **LZRC delta frames (F9-003).** Envelope version 4, flag `xdModeLZRC`, store feature `xd4`, raised before the first such record. The planner still prices DEFLATE frames, an upper bound on the result. At publish, each frame's winning program is recoded with LZRC (keeping its dictionary) and decoded back before use. A frame takes it only when the bytes saved pay for the extra decode (25 ns per program byte, measured) at the profile's read rates (archive: every smaller frame; mixed: 1 B/µs whole, 20 B/µs sparse). Hot and warm tiers never take it. | Tables below. The DF28 binary refuses an xd4 store and still reads the control store ([oldreader](raw/oldreader.txt)). Transfer to a peer without xd4 is refused. Tests cover malformed lengths, streams, flags and missing descriptors, plus fuzzing, lifecycle, prune, repair, tier move and replan. |
| **Parallel frame decode on replay.** The uncached LZRC frames that one read covers are decoded together (up to 8). | Depth-1 replays, serial → helpers: yq 156→82 ms, sed 47→25 ms. |
| **Byte-bounded served frame cache.** A served read keeps 16 decoded frames per delta body, and more while they hold ≤ 8 MiB. | Before, a depth-2 sed replay decoded 372 programs for 151 frames. Control (DEFLATE) replays got faster: grep 34→17 ms, TypeScript 16→7 ms ([replay](raw/)). |

## Delta-frame storage (cold allocation after cold recode, archive profile; control = DEFLATE frames)

| family | dev | | family (holdout) | |
|---|---:|---|---|---:|
| yq Go ELF ×4 | 6.38 → **5.88 MB (−7.8%)** | | sed tar ×4 | 2.80 → **2.72 MB (−2.8%)** |
| grep tar ×4 | 2.96 → 2.92 MB (−1.2%) | | caniuse JSON ×4 | 0.545 → 0.537 MB (−1.5%) |
| TypeScript JS ×4 | 1.741 → 1.733 MB (−0.5%) | | caniuse SQLite ×4 (windowed) | 7.41 MB, unchanged |
| mime JSON/SQLite, .tgz, .txz, random | unchanged | | .tgz, .tar.xz | unchanged |

Families with deltas: dev −4.8% (archive) and −4.4% (mixed); holdout −0.8%, because the 42 MB SQLite uses windowed records (>32 MiB), which have no LZRC frames (F9-005). No family grows, and every lane verifies. Optimize CPU is 1.00-1.24x the control. The control reproduces DF25's published bytes exactly. BusyBox (DF25 holdout) is NOT RUN: egress is blocked.

## Read cost of LZRC frames (whole replay of each delta version, helpers free; [replay_sum.py](replay_sum.py))

LZRC programs decode at about 37 MB/s, DEFLATE at about 290 MB/s. Against the new, faster control:
- depth 1: 1.1-1.6x (yq 64→82 ms, sed 22→25, grep 8→9, caniuse 4.6→5.3);
- depth 2: 1.35-3.1x (yq 103→228 ms, sed 21→66, TypeScript 7→13).

Against the DF28 engine (16-frame cache, DEFLATE frames), text and tar families at depth 2 are at parity or
faster (grep 34→24, TypeScript 16→13 ms). yq at depth 2 is 2.2x slower, the price of its −7.8%. The signed
GET panel reads only each family's current version, which is a pin in both lanes, so it is noise. Two
runs flipped, and that rule was replaced before holdout ([FROZEN](FROZEN.md)).

## Contract changes

- **The plan is an upper bound for LZRC-framed deltas.** The B8 and B10 tests require the optimizer's
  materialized model to equal its plan exactly. With LZRC frames the realized model is smaller (B10 by
  746 B, B8 by 14 B; yq lanes by about 0.5 MB). Those two tests now pin DEFLATE frames, where equality
  still holds exactly. `TestDF29LZRCFrameLifecycle` requires model < plan when LZRC frames publish. The
  planner chooses with DEFLATE prices: an option that only LZRC would make worthwhile is not taken.
- `TestDF21LocatorRunsLifecycle` failed intermittently: 1 in 20 runs on the DF28 binary, 4 in 20 on DF29.
  A PUT is visible before the test records it as acknowledged, so a concurrent GET could return a body
  the reader did not expect yet. The test now also accepts the body in flight; any body never written
  still fails it (0 in 20 after the change). No engine path of DF29 is involved (hot DEFLATE packs).

## Negative and limiting results

- **Coder speed:** LZRC already matches liblzma at the same settings. Decode: TypeScript 66 vs 88 MB/s,
  yq 34 vs 35, weights 17 vs 14. Encode: 3.0-3.5 vs 3.7-4.7. Depth and nice length barely change
  encode speed (the optimal-parse DP dominates). xz's own fast modes cost +3.5 to +5.9% bytes. No fast
  lane was adopted.
- A nested base-frame prefetch made serial replays slower (base frames were evicted before use), so it
  was reverted. A semi-static literal model is not pursued (F9-007 DISPROVEN).
- Real cloud, real media and power loss are NOT RUN. Timings come from one shared, noisy 4-vCPU VM.

## Qualification ([raw/qualification.txt](raw/qualification.txt))

The root suite ran once, from one compiled binary, in 10 disjoint partitions: **1888 PASS, 239 SKIP,
0 FAIL** (2127 entries; the skips are env-gated lab lanes and corpora). Targeted `-race` on DF29, DF16,
DF21, DF23, DF25 and DF28: 0 races. Fuzzing ran on the LZRC frame payload, the LZRC block decoder,
residual and DF16 frames and the delta envelope. `go vet`, gofmt, both source maps, the standalone
stdlib-only build and identity are clean. Old-reader refusal is shown with the DF28 binary.

## Handoffs (DF30 and later)

1. Windowed records >32 MiB: residuals and LZRC frames (F9-005; caniuse SQLite unchanged here).
2. Price LZRC frames exactly at plan time for the chosen options (restores model == plan). Price nested
   frame decode in the read model, or keep LZRC frames off for the bases of deltas (depth-2 cost).
3. Shared per-record program context (F9-010), 128 KiB cold records (F9-008), LZRC prefix fetch (F13-005).
   F15's COVER cold dictionary patch (no format change) was not evaluated here.
4. Cache canonical .tgz recipes (F9-006). The DF23 clustered raw sparse read and saturated-link
   regressions are network policy, not investigated here.
