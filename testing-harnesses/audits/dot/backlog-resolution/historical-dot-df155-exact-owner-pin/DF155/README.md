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
   rewritten pack takes its sketch from its sources or the staged bytes. At most 2^20 samples (6 MB) for a store.
5. The planner charges the coming rewrite of a raw chunk by the same bar (`pendingWrite`); level on the development set.

## Held-out results of this part alone (code/HOLDOUT.md, fixed before its fetch, one freeze, two interleaved runs; raw/holdout.txt)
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

## Integration of DF152, DF153 and DF154
All three were READY on the common pin with released leases; merged heads ab93a98f, 41573efb and 90514f95. Each keeps its own report.
- **One path for rewrites.** DF152's `maintMergeRepeats` and this part's rent became `maintRealize`: DF152's window sketches (one in 1024 instead of 512, kept in the ledger) and its limits-aware
  `repeatGroup` choose, for both the 25% bar and the rent. One scan of a record serves its family (`relatedRecords`) and its pack's sketch.
- **Siblings.** DF152 writes a pack per family; at the lower bar those would have been joined and split again for ever. The ledger knows which packs one rewrite wrote, and what they
  share counts for nothing between them. 120 quiet days write nothing after the last paid rewrite.
- **A defect found by the gate.** DF153's proof set accepted a base that rotted on disk after an earlier proof of the same operation had read it; the pin refuses it. Every proof now reads the
  stored bytes itself and compares a keyed tag (DF130's) before it reuses a chunk, and decoded programs stay within one proof. This costs about half of what sharing between
  records saved (three.js 1.6 to 3.2 ms per MB, pin 4.1; vue 3.1 to 6.3, pin 9.4), so **DF153's "one set" and import figures do not hold for this engine**. Its savings within a proof and in planning do.
- `TestDF155GroupLifecycle`: joint blocks, edit stacks, families, archives, numbers and random data in one served store, over releases, deletion, restart, rest and transfer, and the same without any shared form.

**Published engine against the pin**, held-out families in one store, optimizer on, two interleaved runs (raw/integration.txt): store **-8.8%** (mean -2.7%), maintenance CPU +9%, writes 1.8x,
CPU to read everything +16% (float weights are decoded now). DF154's families of large contents were not measured again on it.

## Gates (raw/gate.txt)
- `fast`, first run: **exit 1**, 2448 pass, 2 fail: the defect above, and a fixture that expected a second sample after a restart. After the engine was corrected it ran again: exit 0, 2451 pass, 292 skip, 0 fail.
- **`authority`, once: exit 1**, 941 s; 2747 pass, 282 skip, 1 fail, and natively 114 pass, 11 skip, 0 fail. TestB10SpliceOptimize compared a plan with DF152's shared prices to a model that has none.
  It now asserts that the two differ by exactly the bytes the plan reports as shared, and passes in both strict lanes. No engine line changed.
  **The gate was not run again as a whole, so this is a failed gate with a focused correction, not a clean authority run.**
- Measured costs of 30 new tests were added: 305 of 3155 (9.7%) have none. Not run: race lanes beyond the named tests, root-qualify, qualify.
