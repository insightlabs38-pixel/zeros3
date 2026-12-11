# LR490: online repack pacing trades foreground tail against drain time

Stock DF71/72, two-core Go configuration, 4 rotated pairs per shape. 98,560 scheduled signed 4 KiB reads returned exactly the expected 206 bytes. Within each shape all three maintenance arms rewrote four packs, retired sixteen, and wrote/reclaimed identical bytes. Every run passed deep verification. No new policy or engine patch.

| Input | Arm | First burst p99 | All bursts p99 | Median pass |
|---|---|---:|---:|---:|
| Compressible | no maintenance | 1.76 ms | 91.88 ms | — |
| Compressible | existing unpaced, 2 workers | 11.92 ms | 44.11 ms | 200 ms |
| Compressible | existing 50% duty, 2 workers | 7.68 ms | 49.08 ms | 363 ms |
| Compressible | unpaced, 1 worker | 3.73 ms | 85.06 ms | 257 ms |
| Mixed texture | no maintenance | 1.73 ms | 2.03 ms | — |
| Mixed texture | existing unpaced, 2 workers | 9.03 ms | 4.97 ms | 211 ms |
| Mixed texture | existing 50% duty, 2 workers | 4.02 ms | 3.39 ms | 349 ms |
| Mixed texture | unpaced, 1 worker | 3.99 ms | 2.42 ms | 256 ms |

Numbers are medians of per-run p99s measured from scheduled request time, not pure service latency. The compressible no-maintenance control itself missed 15 ms on 1,112/12,320 requests; its all-burst tail cannot establish a pacing win. On mixed texture, duty pacing improved first-burst p99 in 4/4 pairs but took 66% longer to drain the same work. One worker improved it in 3/4 pairs for a 22% longer drain, but one run drove the worst aggregate 15 ms miss count of the mixed maintenance arms. Overlap-window tails are illustrative, since treatment changes window length.

Use as a contention signal, not grounds for a default. The next holdout halves offered load and uses exact regular members from pinned curl, nginx and jq releases so that a saturated idle control cannot be mistaken for maintenance cost. The [paper-to-test mapping](METHOD.md), [individual runs](focused.log), [paired summary](summary.log) and [request totals](replay-totals.log) are included.

Configuration note: the `serve` CLI caps maintenance workers at half of Go's scheduler limit by default, rounded down with a floor of one. This two-thread experiment explicitly overrode worker counts. The one-worker arm is the existing CLI default at two threads; the two-worker arm is a deliberate override, not a proposed default to replace.
