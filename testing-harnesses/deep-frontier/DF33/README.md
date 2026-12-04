# DF33 · Pack-local compression context

**Verdict: DF33_EFFECTIVE** (frozen holdout R1-R6 pass; strict root suite, targeted race and fuzz pass on the final
engine: `raw/qualification.txt`).

Cold packs keep independent 64 KiB LZRC blocks, each primed by one pack-local dictionary. DF33 makes that context
selected and sized instead of sampled at a fixed 32 KiB. On a held-out panel that no audit had used, cold pack bytes
fall **19.2%** (27.32 -> 22.08 MB) and whole-store allocation **14.0%**, with no family growing. Reads get cheaper,
not dearer. Rebalance CPU rises 10% on the holdout and 23% on dev.

| holdout family (medians of 2 alternating reps) | cold pack bytes | store alloc | remote sparse 4 KiB bytes | rebalance CPU |
|---|---:|---:|---:|---:|
| h-npm (9,662 npm files) | 9.42 -> 7.31 MB (-22.4%) | -12.5% | -11.0% | -4% |
| h-json (CLDR locale names) | 5.87 -> 3.28 MB (-44.2%) | -31.4% | -26.5% | -21% |
| h-bin (6 Python extension wheels) | 5.49 -> 5.14 MB (-6.5%) | -6.4% | -9.1% | +53% |
| h-ver (react-dom x4, CDC lane) | 0.736 -> 0.598 MB (-18.8%) | -18.1% | -33.2% | +73% |
| h-src (express x4 source history) | 0.178 -> 0.148 MB (-16.8%) | -10.4% | -17.0% | +167% (0.3 -> 0.8 s) |
| h-mix (.d.ts + .so + random) | -0.6% | -0.5% | -9.7% | +118% (0.8 -> 1.6 s) |
| h-rnd (random, .tgz) | 0 | 0 | 0 | noise |
| **aggregate** | **0.808x** | **0.860x** | **0.874x** (GETs 0.897x) | **1.10x** (wall 1.04x) |

Also on the holdout: whole-read CPU 0.77x, local 4 KiB ranges 0.90x, local + remote bytes after offload 0.88x,
peak RSS <= 173 MiB. Dev (13 F15 families + a mixed store, `raw/dev-final-compare.txt`): cold -5.3%
(jsonA -42%, jsonB -39.5%, can-json -26.6%, npmA -14.3%, ts-js -10.1%, binB 0), allocation -4.9%,
rebalance CPU 1.23x, wall 1.27x. Every lane read back every current and retained version by SHA-256, locally and
from the offloaded copy, and passed `verify -deep`.

**Engine changes** (`zeros3.go` sha256 `f1fcbb9c...`; one cold staging path serves compact, repack, rebalance,
online placement and remote compaction):
1. `selectNativeDict`: candidates are DF23's sampled dictionary and COVER selections (F15, after Liao et al. 2016)
   of 32 KiB, 64 KiB, 128 KiB and 256 KiB - 4, never over 1/16 of the batch. Each is trial coded on a probe of block
   starts (<= 2 MiB, concurrently). The best net of two stored copies wins; none wins if nothing pays. This fixes
   F15-002 (binB keeps its DF23 dictionary).
2. Format: a codec-7 record may hold up to 256 KiB - 4. Store feature `packndict2` is made durable before the first
   such pack is published. The DF32 binary refuses such a store by name and still reads stores whose dictionaries
   stay at 32 KiB (`raw/oldreader.txt`). No multipart dictionary was needed.
3. Reader: F15's window pool. A cached dictionary lends decode windows whose prefix already holds it, and the
   parallel block decoder no longer allocates a scratch window for it.
4. Remote stubs index only the dictionary copy that blocks cite. The second copy was never read through the
   index, and keeping it doubled the local cost of larger dictionaries.
5. Exact audit patches: Dot MA6-001 (encoder scratch base) and MA7-001 (dictionary training copy).

**Negative / set aside.** Several dictionaries per pack (F17) do not pay once the single context is sized. Even with
an oracle assignment a second dictionary loses on 6 of 7 dev families, and a mixed pack gains 0.8-1.1%
(`raw/multi-oracle.txt`). Predecessor (chained) context was not built: versions belong to the delta lanes, and chains
break independent access. A pure COVER rule without the incumbent candidate regressed binB (+0.2%).

**Costs and limits.** Selection runs once per staged cold pack: 0.8-1.4 s of wall time per 32-72 MiB batch on 4
workers, bounded by its sample (<= 32 MiB) and probe (<= 2 MiB). Small packs pay proportionally more (h-src
+0.5 s). Resident dictionary cache: up to 64 x (256 KiB + model), about 17 MiB, against 2 MiB before. All
numbers come from one 4-vCPU host. Remote numbers use a local S3 endpoint behind a 20 ms / 200 Mbit/s emulator,
not a real provider. The page cache was not dropped. No power-loss claims (process kills only).

**Qualification.** Root suite strict PASS: 2161 tests, 1917 pass, 244 policy skips (11 added, none removed). One
exact acknowledgement covers `TestFB08NativeStreamKeepsVerifiedPrefix`, a pre-existing test race that fails at the
same rate on the DF32 binary (`raw/fb08_stream_flake.txt`). The first targeted race run found a real data race in
the new selector's trial workers (`raw/race-first/`). It was fixed (a215479) and the cold packs stayed byte-identical
on the holdout. Race (66 tests), fuzz (4 targets), 7/7 mutants killed, old reader, standalone and reproducible builds
all pass on the final engine. Authority gate NOT RUN: no authority code changed.

Files: `LEDGER.md` (reconciliation, dispositions), `METHOD.md`, `FROZEN.md`, `REPRODUCE.md`, `IDEAS.md`
(hand-offs DF34-DF37), `raw/` (receipts), `code/` (fetch, compare, source-map tool).
