# DF192: a slice finds similar contents anywhere in the store

Baseline research/next 63e85fbd (DF188-DF191, engine 6979dffe). Contributor slot 1; DF195 integrates and qualifies. MB = 10^6 bytes, store without the plan cache.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" is in no branch; DF128, 137, 152-155, 171, 173, 174 and the current source were used, perf-book was not consulted.
**Outcome: names no longer decide what online maintenance can share. Releases of large files in directories named by letters or digests end 33-37% smaller, as small as under numbered ones. No format,
store feature or flag.**

## What was missing (raw/dev.txt)
- A slice of the scheduler models the families that changed and the numbered directories next to them (DF125). Releases named by commit, branch or tenant never met. Matches between families waited
  for a slice over the whole store, and a store that removes nothing never runs one (DF171).
- Six families of large files, one release at a time, pin: 74.2 MB under numbers, 82.3 under digests, **107.1 under words**; a forced whole-store slice then still leaves 84.2.
- **Defect of the pin:** a base that belongs to another family was priced as if the slice alone held it. A later slice of the delta's own family therefore put the content back into chunks.
- Compared and not taken: windowed targets with two unverified bases (single bases already reach the best of the store here); more candidates per target (8 instead of 4: nothing).

## What was built (zeros3.go, section 16e2b; OPERATIONS)
1. **Sketches.** Each content of 32 KiB and more leaves its 64 coarsest region fingerprints, some 0.3 KB, in `plan-cache/kin` (disposable, checksummed, at most 64 MiB). Levels nest, so a part finds the
   whole it came from.
2. **Nominations.** Contents without a sketch are new. They are joined with the file in two sequential reads and no index in memory (180 000 sketches: 0.06-0.14 s). At most four outside contents
   each, with the live bases of their records, enter the slice's graph, only if they cover a quarter more than anything already in it. From there everything is as before: verification, prices, proofs.
3. The base of another live family counts as stored whatever the slice selects (the defect above).

## Held-out results (code/HOLDOUT.md, fixed before the fetch; raw/heldout.txt; every object read back, `verify -deep` clean)
| one release at a time, pin to new | store at the end, MB | mean | CPU of the arrivals, s |
|---|---|---|---|
| **large files (6 families), words** | 188.4 to 118.6 (**0.63**) | 0.66 | 269 to 430 (**1.60**) |
| the same, digests | 160.6 to 106.8 (**0.67**) | 0.68 | 380 to 526 (1.39) |
| the same, numbers (control) | 117.9 to 117.8 | 1.00 | 438 to 441 |
| **npm packages (6), words**, two rounds | 25.4 to 22.6 (**0.89**) | 0.89 | 127 to 145 (1.15) |
| the same, numbers (control), two rounds | 21.8 to 21.3 | 0.99 | 182 to 179 |

- **Missed:** arrival CPU at most 1.4 for large files under words; it is 1.60. That is what the pin spends under numbered names: the pin saved the work by not finding the match. The rest was met.
- **Recall:** on both held-out sets the best program over the four nominated contents equals the best over all fingerprints of the whole store; on development sets it is within 1%. Equal file names do as well
  there, but not where bundles carry digests in their names (mermaid, monaco and three more: 2310 KB by name, 1114 by sketch, 1106 best).
- **Reads** of contents of 1 MiB and more (packages, words): first 4 KiB, 1 MiB and whole all level or cheaper on average (0.63, 0.82, 0.96 of the pin's CPU).
- The engine measured differs from the final one by a check that could never matter; one round on the final one gives the same (22.5 MB).

## Limits
- Small files gain little: development packages (mean -1 to -3%, CPU +20%) share through their packs already, and single runs move by 5% with the time of a pack's rewrite.
- The plan cache grows where matches are found (large files, words: 9.6 to 38.6 MB). It is disposable. Peak memory was not measured; what enters a slice is bounded by 1 GiB of content, like the siblings.
- An arrival is matched once, against what is there then. Contents below 32 KiB, encrypted or compressed ones have no useful sketch. Sketches of removed contents stay until a whole-store slice or the bound.
- One host; one run per cell for large files; arms side by side. The join was timed on synthetic sketches.

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
zeros3_df192_test.go: 4 tests, 1 fuzz target. With the neighbouring planner, scheduler and plan-cache tests 76 pass in each storage mode, 0 fail, 147 s; race clean on the new ones. All ten planted defects are caught, five
only after the tests were sharpened. No existing test changed.

## For DF195
- Nothing reserved. `rgBuild` calls `nominate` after the siblings; `keepKin` runs before the cache is finished; `generate`'s extraction moved into `extract`. A bound per family in `generate` sees nominated contents as nodes.
- `rgPlanCache.near` keeps other families' cached analysis when a slice only borrowed contents. Report field `nominated`; `OptimizePolicy.noKin` is the control.
- Regenerate source map (one new row in srcmap.py) and producer sums. Commands: `export S=<scratch>`; headers of code/*.

