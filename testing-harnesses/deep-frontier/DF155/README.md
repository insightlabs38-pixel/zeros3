# DF155: when a sealed pack is worth writing again

Baseline research/next 3286e72a (DF148-DF151, engine 41fabe8c). Integrator of DF152-DF155 (integration and gates: last sections). KB = 10^3
allocated bytes without the disposable plan cache. Host: 4 vCPU, ext4, Go 1.27.5.
**Outcome: space a rewrite would free pays for the rewrite over time, on by default. No format, feature or flag is new.**

## What was missed (raw/dev.txt)
- A raw pack was coded only for a 25% gain, judged by coding samples alone. An ephemeris (20%) and half-precision weights (15%) stayed raw for good, and
  compressed files that repeat one another (wheels, jars) looked incompressible: no coder finds anything in one of them. A lower bar does not
  help those (0.10 and 0.03 tried: the store shrinks by 0-12%, against 14-65%).
- Packs that repeat one another were looked for among the 32 smallest only, after reading each again in every process.

## What was built (zeros3.go, section 13d2: maintRealize)
1. **Rent.** A pack accrues the bytes a rewrite would free times the time it has held them. It is rewritten when that equals the price, two days of its own
   size: 10 days for a fifth, 32 for a sixteenth, never for less. So a rewrite never costs more than the store already paid
   for not doing it, and data that is deleted soon costs nothing. The 25% rules act at once, as before.
2. **What counts:** the sampled coding gain, segments the pack holds twice, dead bytes from the day a pass sees them, and its part of what a group of packs repeats. What
   requests read of a raw pack is taken off (decoding costs 2 ms per MB), so a pack read whole several times a day stays raw.
3. **Groups by similarity.** A group starts from the pair that shares most for its size, or the packs rewritten anyway, and grows by what adds most.
4. **A ledger** (`plan-cache/packs`): sample, sketch and rent of each pack, disposable, checksummed. Each pack is examined once, also across restarts; a
   rewritten pack takes its sketch from its sources or the staged bytes. At most 2^20 segments (15 MB) for a store.
5. The planner charges the coming rewrite of a raw chunk by the same bar (`pendingWrite`); level on the development set.

## Held-out results (code/HOLDOUT.md, fixed before its fetch, one freeze, two interleaved runs; raw/holdout.txt)
| | logical KB | pin | new | maintenance CPU s |
|---|---|---|---|---|
| pillow wheels, 2 releases | 123734 | 58380 | 33886 (**-42%**) | 0.1 to 12.0 |
| pythia-160m, float16 | 24000 | 24134 | 18604 (**-23%**) | 0 to 3.2 |
| de432s ephemeris, float64 | 10895 | 11006 | 8954 (**-19%**) | 0 to 1.3 |
| closure-compiler jars, 4 releases | 58684 | 21742 | 21139 (-3%) | 0.2 to 0.5 |
| rpds and msgpack wheels, bge float32, three text collections, fonts | 101729 | 37767 | 37761 (0) | 13.1 to 13.3 |
| everything in one store, optimizer on | 319041 | 126185 | 116003 (**-8%**) | 64 to 73 |

- With two releases kept, nothing is held long enough: sizes level (three.js +5% at the end, +2% on average), CPU +4%.
- Development: charset wheels -25%, markupsafe -34%, jackson jars -65%, ephemeris -20%, float16 -15%; text level; all in one store -15%. Rewrites freed 0.7-3.6 times what
  was expected of them, mostly 0.8-1.2.
- After a restart a pass reads 0.6 MB of the small mixed store instead of 7.7.
- Reads (raw/reads.txt, cold caches, one core): numeric records cost a decode, 4 KiB p50 0.11 to 0.25 ms, 1 MiB 1.2 to 3.0 ms. Wheels: p50 level, 4 KiB p99 0.28 to 0.51 ms.

## Tried and not kept
Lower fixed bars (above; vue grew by 28% once). Sketches of every raw pack at once: opaque packs are read after four days instead. Gains without a
sampling margin: a 670 KB pack was rewritten for 1 KB; a sum of n segments now counts less one standard error.

## Limits
- Prices are one host's CPU against list prices of storage; the lab moves the clock, no store aged in real time. One rate for all coders.
- Maintenance writes more where it pays: 79 against 34 MB in the mixed store. Rent since the last daily save is lost with the process, except a raw pack's, which is
  counted from its file time. Reads before a restart are forgotten; low gains then wait an hour.
- Packs over 64 MiB of content join no group. Cold and remote packs keep their rules (DF117, DF118). Offline repack keeps its fixed bar.
