# DF129: lifetime-aware representation selection and reconstruction-cost economics
Contributor slot 2 of DF128-DF131; DF131 integrates, qualifies and publishes. Baseline research/next 16e2c009 (engine ca0edac9).
Tested candidate engine blob b8748fc2 (commit b88eef55; later commits hold only lab code and this report). No store
format, record, wire or request change. **Outcome: measured read and write prices are adopted; lifetime prediction is rejected.**

## Cost map: what the planner priced wrongly
1. **Whole reads.** A delta was charged by the size of the object and its depth. Against measured first reads the usual delta was
   1.8-2.0x overpriced, and the slow ones (large programs) underpriced: rms log error 0.42-0.46. The cost is in the program,
   and in its codec: DEFLATE programs 29 ms/MB, LZRC 106 (raw/fit.txt; rms 0.20, also on the half not fitted).
2. **Writes.** A new version kept as chunks looked free. It is ingested raw, and maintenance then writes it again compressed.
3. **Kept pins** paid a record lookup that the equal CDC option did not. Once `hot` admitted a delta it replaced a pin by the same
   pin in every pass, for ever (on the baseline too, with a looser whole budget). A real self-reinforcing churn, fixed.
4. **Retirement was already handled.** Slices replan after a prune, so a retired base survives in only 4 of 156 held-out epochs.

## Changes (zeros3.go; tests zeros3_df129_test.go)
- `rgWholeModel`: a whole read is priced by records, bytes returned, base bytes by form, and program bytes by codec. Reads with a
  codec replay (canonical, ZN7, SST, managed) keep the old terms, because their costs were fitted beside them.
- `pendingWrite`: raw content that maintenance would compress is charged that write while a selection keeps it, once if shared.
- `rgOpt.pin`: a kept pin reads like the CDC option that writes it.
- `mixed` (the serving default) values 1 ms of a first whole read at 4 KB instead of 1 KB. DF29's LZRC choice uses the same rate.
  `archive` weights are unchanged; `hot` keeps its budgets, which now admit deltas that really read within 2x.

## Results (real scheduler, slices and passes in process; every live version read back exactly; new/baseline)
**Second held-out set** (6 families, 3 retention patterns, fixed before its fetch, nothing tuned after; raw/second.txt):

| geometric mean of 18 cells | end storage | mean storage | device writes | CPU | first whole reads, all | slowest read |
|---|---|---|---|---|---|---|
| new / baseline | 0.998 | 1.016 | **0.876** | 0.925 | **0.90** measured | **0.88** measured |

- Large binaries gain most: sentry-cli slowest 507-728 to 295-464 ms, canvas 0.82-0.90x, aiohttp wheels 0.66-0.77x.
- Small text (mathjs, cytoscape, mdi) is level: 5-20 ms reads, 0.94-1.33x, with too few milliseconds to call either way.
- Worst cells: storage +6% (aiohttp, mathjs), writes 1.36x (sentry-cli, sliding window: it moves its root earlier).
- **The first held-out set failed my first candidate**: +3% mean storage (up to +17%), because one price for all programs hid
  the codec and cut links that DEFLATE makes cheap. Change 1 got its codec term from it; it counts as development data since.

**Server A/B**, same held-out set (DF125 s3panel, 12 epochs, `-maintenance optimize`, base/new/new/base; raw/server-life.jsonl):

| two runs each | baseline | new |
|---|---|---|
| store total, epoch 7 (345 MB live) / end (212 MB), MB | 110.5 / 77.3 | 114.3 / 77.9 |
| maintenance CPU, s; writes, MB | 304, 279; 221, 222 | 323, 314; 226, 217 |
| cold read of all releases, epoch 7 / end, s | 2.65, 2.34 / 1.38, 1.22 | **2.02, 1.67 / 0.92, 0.92** |
| cold whole-read p99, epoch 7 / end, ms | 385, 345 / 338, 279 | **285, 230 / 231, 228** |
| warm whole-read p99, epoch 7 / end, ms | 307, 256 / 245, 261 | 242, 233 / 267, 233 |

Mixed: cold reads take 0.71-0.74x the time, but **maintenance CPU is 9% higher, storage 3% higher while histories grow, and the lab's
write and CPU savings do not appear**. With foreground load (one pair, raw/server-life-fg.jsonl) 64K GET p99 in epochs 5-8 is 6.5-9.4 ms
against 10.6-12.5; the store ends 5% larger (86.1 against 82.3 MB, mostly small-object segments), and one 16K PUT p99 was
14 ms (3 on the baseline). One pair does not settle these.

## Alternatives compared (dev, raw/dev-policies.txt, dev-weights.txt; new/baseline; the policies ran with the first price)
| policy | mean storage | writes | CPU | slowest read (modeled) |
|---|---|---|---|---|
| adopted: weight 4, final price (6 cells) | 1.02 | 0.97 | 1.03 | 0.53 |
| survivor horizon told the exact survivors (hindsight) | 1.04 | 1.05 | 1.10 | 0.69 |
| survivor horizon, newest only | 1.05 | 1.10 | 0.96 | 0.72 |
| newest version always the root (reverse deltas) | 1.05 | **1.37** | 0.90 | 0.83 |
| hard budget: 3x the plain whole read | **1.16** | 0.92 | 0.80 | 0.46 |
| weight 8 on the old price | 1.07 | 1.06 | 0.99 | 0.72 |
| weight 8 / 16 on the first price | 1.01 / 1.07 | 0.98 / 1.06 | 0.97 / 0.99 | 0.80 / 0.72 |

Rows cover 8 to 12 cells (missing cells are marked in raw/), so compare large differences only.
**Why knowing lifetimes does not pay here.** The visible optimum is found again after each prune, and the old root already
serves the versions that follow it. A horizon can only buy the re-rooting early, and it buys it with bytes and writes that
the hindsight run never earned back. So neither observed nor declared retention steers the default; DF17's option stays.
Bhattacherjee et al. (VLDB 2015) treat the retained set as fixed and leave the online case open; RevDedup (TOS 2014) keeps the
newest version whole for restore speed, which here costs the 1.37x writes above. F40 is a different question: it
ordered records in packs by expected death, and lost to a reclaim threshold.

## Limits
- One host, one file system, 18 real families and a random control, histories of 6-8 versions; no fork or lone-survivor cell was run (the lab has
  both). Storage while histories grow is 2-3% higher: that is the price of the reads.
- Prices are CPU of a first read. Cold device time, and a deep program decoded again when it exceeds the 16 MiB cache (DF127's
  100 MB ELF), are not modeled. LZRC-compressed pins are priced as DEFLATE.
- A slice can still fail one publication when a retired record that is not collected yet blocks a new depth (7 of 54 baseline cells, 1 of 18 held-out cells now);
  the next slice repairs it. Collecting before planning did not remove it.

## Tests (no fast, authority or other blanket gate was run)
- zeros3_df129_test.go, 6 tests. Affected suites (planner, plan cache, scheduler, read model, representations, B4-B10): 603 pass, 0
  fail normally; 493 pass, 0 fail with ZEROS3_G1_RETIRE_ALL=1 (raw/suites.txt). `TestAuthority*` runs natively, as in the gate.
- An intermediate engine failed TestB6HistoryApplyConverges; that exposed item 3 of the cost map. The assertion is unchanged.
- Compatibility: a store written by the new server verifies deep on the baseline binary, which then replans it with no change and no
  failure, and the new binary verifies the result. Same store format and features. Rolling back is replacing the binary.

## Interfaces for DF131 (and DF128)
- Plan-cache kinds: `L` entries end with one flag per component (LZRC program). `L` keeps the executable identity, so old
  entries are misses. The model is part of the `R` and `S` keys; `S` also binds the pending write. Regenerate the source map
  and producer sums once on the combined tree (srcmap.py, ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity).
- New per-component arrays `cprog` and `cpend` are filled in `rgGraph.comp`; an option builder that bypasses `comp`/`deltaShell`
  must fill them. DF128: candidate generation, shortlists and `P` entries are untouched. Candidates are priced as DEFLATE.
- DF130: packed or compressed ingress makes `pendingWrite` zero by itself (it looks for raw pack records); nothing to change.
- DF125/DF127 numbers for planner choice under `mixed` do not carry over; their read path is untouched.

## Commands
code/zeros3_df129lab_test.go.txt goes to the root as a _test.go (tag df129lab; header lists the variables); code/grid.sh runs cells,
cmp.py and diff.py compare arms, modelfit2.py fits the price. Corpora: DF127's fetch127.py with code/corpora.tsv. Server:
DF125's s3panel, life lane, `-online`.
