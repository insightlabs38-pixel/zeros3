# DF169: locator runs refer to the pack indexes instead of repeating them

Baseline research/next d1a28c22 (DF164-DF167, engine ca04c184). Contributor slot 2; DF171 integrates, qualifies and publishes. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. The "Atlas" notes are in no branch I can read; DF14, 21, 62, 63, 104, dot's LR3, LR131, MA3, MA5, MA196, MA2768-2780 and the source were used.

## Cost map of the pin (raw/costmap.txt)
- **Below 1 Mi records every record is resident**: 55 bytes each, half the heap of a store with 300k small objects (the other half is namespace pages, about 80 bytes a key),
  and every open reads and sorts every pack index.
- **Above it, run files repeat the pack indexes**: 58.5 bytes a record on disk, 13% of a store of 1M 256-byte objects. Negative lookups cost 20 ns resident, 100-200 ns in runs.
- **Run merges starved**: a resident level that belongs to the open segment was spilled in vain and ended the background work; nine runs stood where three were due.

## What was built (zeros3.go 4c; ARCHITECTURE "Physical locator")
1. **A row is an 8-byte reference** (`ZSLRUN02`): the entry's ordinal in its pack's own index, 16 more digest bits, a 16-bit check of the entry. A fingerprint match reads the entry
   and compares all 32 bytes. A run takes 10.5 bytes a record on disk and 2.5 in memory, as before.
2. **Merges stream.** They order rows by the 46 or so digest bits a run holds and read pack indexes only for rows those cannot tell apart (copies). Scans of all primaries mark
   rows first, then read the indexes pack by pack.
3. **Pack indexes are mapped beside the descriptor cache** and unmapped when their path is unlinked or replaced, after the copies in progress: a retired pack frees its space at once.
4. **The resident bound is 131072 records** (was 1048576; `ZEROS3_LOCATOR_RESIDENT` as before), runs merge four at a time (was eight), and a level is spilled once most of it is sealed.
5. **A damaged pack index** under a run is restored entry by entry from the record headers, as far as the run's checks prove it. The run is then kept, and online repair is told.

Runs stay derived: no feature, flag or store format changed. Another version's run is ignored and derived again, in both directions (raw/compat.txt).

## Results (held out: code/HOLDOUT.md; medians, new / pin; the pin against itself in brackets; all rows in raw/)
CONFIRM

## Limits
- Stores below 131072 records are unchanged. A lookup that hits a run costs 0.3-0.6 us more than a resident one.
- **Cold random lookups read 1.7 times the bytes** (6.1 against 3.6 KB) until the references, 8 bytes a record, are cached; cold lookups in write order read 0.38 (raw/cold.txt).
- An entry the headers cannot restore (a compressed format 2 record whose digest bytes 8-31 are damaged) is not found until the pack is repaired. The pin's runs held a second copy of it.
- One host, no memory limit imposed, no store past 3M records; sizes scale by construction, times were not measured there. Packs beyond 16384 are read instead of mapped.

## Tried and not kept
Finding a spilled record's entry by binary search in the mapped index (ingest CPU +7%, peak memory +16%); fan-in 8 at the lower bound (6 runs, absent lookups 400 against 144 ns);
a bound of 65536 (nothing gained). dot's compact bucket bounds (20% of 2.5 bytes a record) and merged tags were not tried again: runs are few now.

## For DF171
- Tests: raw/tests.txt. Planted defects: raw/defects.txt. New tests need costs; the source map and producer sums are stale by assignment.
- Changed signatures: `locRunLevel.rows` and `runFind` take the snapshot (rows of retired packs are not resolved); `locIndex.find` and `dupsOf` no longer answer for runs, ask `packState`.
- **Any code that removes or replaces a pack file must go through `packFDCache.unlinked`** (all does), or its index stays mapped. `primaries` yields in pack order when there are runs.
- DF168: moving records between packs changes nothing here. A pack rewritten under the same id is safe. DF170: use `bestMany`, which overlaps the cache misses.
