# MA515 complete: exact and useful on duplicate-heavy lookup, not an ordinary GET win

Use the [scope-only patch](ma515-resident-primary.patch) above exact MA511, then regenerate producer identity. Source 14329de9d12053990ed1e88f2fdc8ec23a07c96edb317b3a4066dc0bdbb94162. The disk/fixed-path code still enumerates all locations with the original checks. Resident lookups use existing exact primary selection. Focused native preference, full-tuple controls (size, miss, excluded/bad, retired), fixed-run differential, packed reconstruction and producer identity passed.

Five isolated lookup repeats per disclosed hot-copy model:

| Live copies | Enumerate first | Resident primary | Allocated B/op |
|---|---:|---:|---:|
| 1 | 56.58 ns | 51.02 ns | 0 → 0 |
| 3 | 279.4 ns | 48.94 ns | 0 → 0 |
| 9 | 688.2 ns | 51.48 ns | 576 → 0 |

15,552 exact packed physical 1/4/64 KiB reads in six runs with two same-binary alias runs. Three authentic native shapes under ordinary compaction. Source SHA, selected representation, recipe, and actual pack checks match. In the 4 KiB HAR128 Zstd lane, candidate CPU ratios 0.85/0.86 but the identical-binary alias is 0.79/1.18. The plain HAR16 cohort's candidate is 1.00/1.14 against alias 1.02/1.56. At 64 KiB narrow plain the candidate is +5%/+25% CPU, without a meaningful allocation change. Neither the short cadence nor allocation receive a broad win. **Keep the patch and receipts, do not select it on this stack.** Reconsider only once a native store/op mix establishes significant duplicate-source or locator-pressure prevalence; a small duplicate synthetic does not prove object improvement. Full post-selection race/vet/build not claimed.
