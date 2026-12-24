# DF171: maintenance that remembers what is settled

Baseline research/next d1a28c22 (DF164-DF167, engine ca04c184). Integrator of DF168-DF171 (integration and gates: last sections). MB = 10^6 bytes, CPU = seconds of the process.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" P4/P5/X1 is in no branch; DF54, 101, 117, 122, 125, 130, 152-159 and the current source were used.

## Cost map of the pin (18520 objects of 40 npm packages; raw/dev.txt)
- One package release arrives and one goes: **6.3 CPU-s of maintenance, 0.6 of it for the family that changed**. The rest (89%) are optimizer slices over the whole store, one after every pass that
  removed something (DF54). They change nothing; what they do is drop the cached analysis of removed contents.
- Four fifths of such a slice build joint-block offers for families that are settled, to find that out afterwards.
- A restart without a change: 7.3 CPU-s, all of it one such slice. Nothing the scheduler knew survived the process.
- Packs, marks and pass classification, the part DF117 and DF155 made incremental, take 2%.

## What was built (zeros3.go: 13d4, 16e1b, DF24's cache)
1. **Settled families get no offers.** A partition is signed before blocks are offered: everything the offers and the search read. Signed as one a search left unchanged, it is skipped. A slice over
   the settled store: 7.1 to 1.2 CPU-s, same plan.
2. **Progress survives** (`plan-cache/progress`): pending families, blocked ones and the sweep's account, with the journal position they are complete up to. A start adds the families named by the
   journal after it, also after a crash. Any doubt (other build, policy or journal, folded history, damage) means the whole store once, as before.
3. **Whole-store slices are paid for** by the dead cache bytes, times how long they were held (DF155's rent and price), at the latest at a quarter of the cache; at once after a snapshot went.
4. **A family is settled when a slice leaves it as it is.** A slice that published is followed by one more look at those families: packing its records changes prices. The pin got this from the
   sweeps by accident; without it `TestDF27OnlineOptimizeChurn` failed 5 of 6 times natively, on the pin 3 of 6, now 0 of 8.
5. Two defects: an entry shared with a deleted directory was never superseded (DF125), and composing edits copied a literal again for each of its pieces (quadratic; half of the CPU of family slices).

No format, store feature, flag, stored byte or authority rule changed. Status fields `resumed`, `dead_cache_bytes`, `sweep_due`.

## Held-out results (code/HOLDOUT.md; two rounds each, pin new new pin; means; every object read back, deep verify clean)
| set, arrivals | arrival CPU, pin to new | mean store | store and cache | written | restart CPU |
|---|---|---|---|---|---|
| **confirmation** D: 22 packages, 12 | 32.6 to 16.0 (**0.49**) | 10.44 to 10.53 | +5% | 47 to 48 | 3.6 to **0.17** |
| **confirmation** E: Angular, 16 | 80.9 to 58.8 (**0.73**) | 9.56 to 9.49 | +7% | 70 to 86 | 4.4 to **0.29** |
| first engine A: 24 packages, 12 | 109.7 to 48.3 (0.44) | 11.96 to 11.97 | +17% | 96 to 115 | 6.9 to 0.27 |
| first engine B: small files, 24 | 7.8 to 8.4 (1.08) | level | 0 | 14 to 15 | 0.58 to 0.08 |
| first engine C: nothing removed, 16 | 3.8 to 3.9 (1.04) | level | 0 | 5 to 7 | 0.59 to 0.06 |

- The two runs of an arm differ by up to 20% in CPU (pin, D). **Missed:** 0.35 for A and D (0.44, 0.49), 0.8 and 0.6 for B and E (1.08, 0.73), +15% for A. B's removals never set off a sweep on the
  pin, so there was nothing to save. A led to the quarter bound and to the literal fix; its rows are of the engine before them.
- The gain grows with the store beside the change: development, 40 packages: 75 to 15 CPU-s (0.20) for 12 arrivals; 8 packages that share code, 0.81.
- **Worse:** up to 23% more pack bytes written (more, smaller publications), a plan cache 8-15% larger on average, one more slice per arrival where nothing is removed.
- **What waits for a sweep:** a forced whole-store slice at the end of a run changed nothing on E and on the pin; on D it changed 6-8 records, and the pack rewrite after it took the store from 10.5 to
  10.1 MB (the pin, which swept all along, stays at 10.5). Matches between families, which only such a slice finds, now come weeks instead of a day later.

## Tried and not kept
No sweeps at all: the store ends equal, the cache grows without bound (16.5 instead of 6.7 MB after 32 arrivals). A sweep at half the cache: +17% disk (A). Estimating dead bytes by the
number of removed versions: 2-3 times too high, since releases share most files.

## Limits
- One host, in-process lab with a moved clock. A family slice still reads every manifest outside its families, about 10 us each: linear in the store, now the largest part of a small arrival.
- Changes that no commit names (volumes and file trees are not planned at all; offline `authority` commands) are seen at the next whole-store slice, as before.
- More than 1024 pending families, or 64 MiB of new journal at a start, is still the whole store once.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt.
