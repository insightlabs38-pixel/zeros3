# LR806: Exact copy-budget selection gives little beyond greedy here

Using the native-priced tar and member-tree traces from curl and
libarchive, compare the model's greedy least-live-ratio pack selector
with exact per-epoch reclaimed bytes under a live-copy byte cap. Both
use identical 50% eligibility, pack geometry and open-head bounds.
Fully dead packs need no copy budget. The solver discards dominated
weight/gain states and falls back to greedy above 4,096 states, with
deterministic ties and no future information.

| Check | Result |
|---|---:|
| Independent brute-force cases | 200 exact |
| Replay pairs / modeled decisions | 144 / 411 |
| Improved local decisions / changed final footprints | 6 / 6 |
| Largest additional final reclaimed bytes | 31,385 |
| Largest observed frontier / fallbacks | 8 / 0 |

Only three changed pairs improved final footprint without increasing
write, peak or pack-touch costs; some ordinary FIFO/fixed rows coincide.
The largest local gap was 32,010 bytes, and no libarchive or 4 MiB
case changed final footprint. This does not justify a selector change on
these histories. The comparison is to the experimental ratio model,
not ZeroS3's source-pack-count rule or a global trajectory optimum.

[HATS, FAST '26](https://www.usenix.org/system/files/fast26-ren.pdf) shows
why background reclaim must be evaluated with foreground interference;
this replay tests no request latency. [DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf)
targets dead ranges without rewriting live data. ZeroS3's existing
pack body digest prevents mutating old pack bytes in place. LR804's
separate read-only block estimate is an upper bound, not a discard path.
