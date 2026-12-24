# DF168: dead records leave a pack at the price of a copy

Baseline research/next d1a28c22 (DF164-DF167, engine ca04c184). Contributor slot 1; DF171 integrates, qualifies and publishes. Engine blob 48335666.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 10^3 allocated bytes without the plan cache. **Outcome: online maintenance trims packs, on by default. No format, feature or flag is new.**

## What was wrong (raw/dev.txt)
- DF85, DF101 and F40 ordered records by expected lifetime, and a reclaim threshold did as well each time. DF155 made the threshold a rent, but with one price, two byte-days a byte, for every rewrite.
- A rewrite codes every live record again: 450-1570 ms of CPU per stored MB in coded packs, where the rent assumed about 140. Copying the same records takes 8 (opaque) to 86 (text).
- Dead records also admitted joint rewrites of packs that repeat little: these took 46-67 of 55-84 s of maintenance in the mixes that hold text.
- 13 of 62 packs coded again by themselves did not get smaller: a reference built from more records can be the better one.

## What was built (zeros3.go: "Trimmed packs", carryLivePacksOnce, maintRealize)
1. **Trim.** Live records are copied as stored, behind their reference, into a pack of their own (DF159's stageJoined with one source). Each is decoded and proven; publication, the last
   reread and retirement are the ordinary ones. Records that a tier policy sends elsewhere take the old way.
2. **Two accounts.** Dead records pay the price of a copy: 0.5 byte-days a stored byte (wear of cheap flash) and 0.15 a byte of content (CPU). Coding again must be paid by what a trim leaves: repeats, raw records
   that code, and the part of the reference that served the dead, remembered across trims. Packs under MaxLivePercent, or raw ones a quarter dead, go at once as before, by copy.
3. **A pack coded again alone is kept as a copy** if that is no larger. Online only; offline `repack` is unchanged.
4. The ledger (`plan-cache/packs`, disposable) is `ZPF2`; `ZPF1` is read. An older engine ignores the new one.

## Held-out results (code/HOLDOUT.md, fixed before the fetch; eight collections in one store; pin to new)
| mix, lifetime draw | byte-days a day, KB | dead held, mean delay in days | maintenance CPU s | all writes, MB |
|---|---|---|---|---|
| **frozen engine**: ages, h1 / h2 | -2.8% / -3.6% | 4.2 to 2.2 / 3.8 to 2.0 | -32% / -26% | +12% / **+17%** |
| entropy (wheels, fonts), h1 / h2 | -5.8% / -5.3% | 5.1 to 2.5 / 6.1 to 2.8 | -33% / -35% | +24% / +22% |
| three window lengths; every fourth release pinned | -0.3%; -0.3% | 0.26 to 0.19; 0.38 to 0.28 | -16%; -6% | level; +2% |
| nothing deleted (control) | -0.2% | - | level | +3% |
| ages with the optimizer, one run | -2.8% | 4.5 to 2.4 | -9% | +16% |
| **corrected engine**: ages, h1 / h2 | -3.2% / -3.4% | 4.3 to 1.9 / 3.6 to 1.8 | -36% / -31% | +19% / +21% |
| entropy, h1 / h2 | -6.5% / -6.0% | 5.1 to 2.1 / 6.1 to 2.4 | -48% / -45% | +26% / +24% |

- **Missed: writes on `ages` were to rise by at most 15%.** The other expectations held. The lab ends every run with an exact read of every object and a deep verify.
- The correction came after the held-out runs, from a test: the screen for raw packs counted dead records as coding gain and coded them again. Nothing was tuned; the second rows are a confirmation, not a fresh hold-out.
- Peak size -8 to +1%. Cold ranges of 4 KiB to 1 MiB: p50 and p99 level (raw/holdout.txt).

## Trade-off and alternatives
| trim price per stored byte (dev, first draw) | dead held, tail / opaque | writes | CPU |
|---|---|---|---|
| 0.2 | -38% / -56% | +14% / +38% | -29% / -45% |
| **0.5** | -25% / -38% | +7% / +25% | -26% / -46% |
| 1 | -6% / -20% | -1% / +11% | -26% / -48% |
| 2 | +17% / +3% | -6% / -5% | -30% / -53% |

The sweep charged 0.1 for content and no stale reference yet. CPU, storage and wear together are within 2% over the first three. **Who must save writes sets `trimDays` to 1 and keeps the CPU gain.** For a pack that dies steadily, rent equal to price is the best time.
Not built: lifetime lanes (three negative studies, no new reason); trimming several packs into one (needs `packjoin1`, which DF159 reserves for sets).

## Limits
- One host; the clock is moved; prices are CPU of this host. Lifetimes are drawn (lognormal per object, windows, pinned releases) over authentic content, not observed.
- Packs with a preset dictionary, cold and remote packs are coded again as before. The stale part of a reference is an estimate by content.
- Rent since the last daily save is lost with the process, as before.

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
8 new tests; with 55 neighbours 62 pass, 1 skip in each mode (83 s), 5 more for offline repack; race and ledger fuzz clean; ten planted defects caught. TestDF155DeadShare now expects the
price of a copy. The first version of 3 also ran offline, where the last gate stopped it before anything was removed; DF137's and DF122's tests showed it.

## For DF169, DF170, DF171
- Nothing reserved. New report field `trimmed_packs`. `packUsage.trim` marks a source to copy; `packEncoding.keepSmaller` is set by online passes. DF169: a trimmed pack is an ordinary one to
  every reader and index. DF170: liveness is only read. DF171: trims count against `MaxSourcePacks` and `MaxRewriteBytes` like other rewrites and wake the runner through `rent_due`.
- Regenerate the source map and producer sums; add the costs of the new tests (seconds in raw/tests.txt).

Commands: `export S=<scratch>`; DF155's fetch155.py with code/collections.tsv; code/bld.sh, mix.sh, sum.py, holdout.sh, defects.py. Read: the current source, F40, DF85/101/117/129/152/155/159.
