# LR514–LR516: separating compression similarity from read locality

**No new format/default.** [RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf)
distinguishes similarity sorting from startup hotness grouping (§4.4–4.5).
Its corpus and read-only filesystem objective are not ZeroS3's. We
tested which mechanism survives narrow, cold object reads in a reduced
model, not a RubikFS replication. [HotRAP, ATC 2025](https://www.usenix.org/system/files/atc25-qiu.pdf)
motivates testing shifting hot sets instead of assuming full residency;
its LSM promotion policy is not implemented in this experiment.

## LR514: group data into compressed extents
- Decode real curl, nginx, Git, FFmpeg release trees as **independent
  file objects**. Compare per-file extents, archive order, extension
  order and a bounded shared-fingerprint grouping at 64/256 KiB.
- Exact fragments verified in all 32 fixture/policy cells. Costs include
  8 B/extent and 8 B/fragment for layouts requiring a position map.
  Cold read estimates charge complete touched extents; no file system,
  service latency, dedup, or container-header savings are claimed.
- At 64 KiB, archive order saves 5–25% modeled space vs per-file, but
  median cold 4 KiB transfer increases 3.9–5.3x. The simple feature
  heuristic has no robust benefit over archive or extension order.
  At 256 KiB, grouped per-object whole reads also fetch much more.
  Stronger features (as in RubikFS) are not ruled out; shared decode
  granularity is the dominant issue here.

## LR515–LR516: keep independent reads; share only dictionaries
- Charge each encoded dictionary, per-fragment reference, and independent
  compressed record. Read estimates include dictionary reads on misses;
  all selected records decoded exactly. Small (4 KiB) and larger
  (16 KiB) dictionaries were evaluated independently of grouping.
- Extension order and 16 KiB dictionaries save 9.5–21.6% before ZeroS3's
  existing dedup/compression. Always-cold aggregate bytes for 4 KiB
  requests rise 2.21–2.42x across all four release fixtures. Fully warm
  aggregate bytes are 12.8–17.3% below independent-fragment encoding.
- LR516 replays 8,192 requests per archive/shape, with deterministic
  uniform keys and a synthetic shifted Zipf-like ranking. At 256 KiB,
  every aggregate and p95 misses baseline. At 1 MiB both measures beat
  baseline on nginx, but Git/FFmpeg still lose, and curl p95 worsens.
  At 4 MiB FFmpeg aggregate improves, but cold misses still raise both
  p95s. Cache sizes count decoded dictionary bytes, not Go overhead.
- The holdout reversal matters: these results do not justify adding
  another production representation or default. A narrower follow-up
  would first test a workload where active dictionaries are fewer and
  persistent hit rates preexist, plus actual pack bytes after pruning.

Run `python3 lr514/layout.py`, `python3 lr515/dict_model.py`, and
`python3 lr516/cache_replay.py` with the four release archive filenames.
On audit/dot, the script directories are uppercase. The raw layout log
contains the exact content SHA-256 of each input.
