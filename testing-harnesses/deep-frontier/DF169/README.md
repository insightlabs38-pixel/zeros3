# DF169: locator runs refer to the pack indexes instead of repeating them

Baseline research/next d1a28c22 (DF164-DF167, engine ca04c184). Contributor slot 2; DF171 integrates, qualifies and publishes. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. The "Atlas" notes are in no branch I can read; DF14, 21, 62, 63, 104, dot's LR3, LR131, MA3, MA5, MA196, MA2768-2780 and the source were used.

## Cost map of the pin (raw/costmap.txt)
- **Below 1 Mi records every record is resident**: 55 bytes each, half the heap of a store with 300k small objects (the other half is namespace pages, about 80 bytes a key),
  and every open reads and sorts every pack index.
- **Above it, run files repeat the pack indexes**: 58.5 bytes a record on disk, 13% of a store of 1M 256-byte objects. Negative lookups cost 20 ns resident, 100-200 ns in runs.
- **Run merges can starve**: a spill of a level that belongs to the open segment found nothing and ended the background work, whatever merges were due (seen with a bound of 65536: nine runs, no merge).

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
Final engine, three rounds (`scale` two), raw/final.txt. `git`: the 145721 distinct objects of this repository up to 16 KiB; `linux2`: 66803 files of Linux 6.6 up to 16 KiB;
`scale`: 1.5M synthetic objects of 200 B (3.1M records).

| | git, 300k records | linux2, 137k records | scale, 3.1M records |
|---|---|---|---|
| store, MB | 461.4 / 458.8 | 311.8 / 310.5 | **1122.5 / 1257.0 (0.89)** |
| run files, MB | 2.6 / 0 | 1.2 / 0 | **32.4 / 166.6 (0.19)** |
| heap after open, MB | **27.3 / 39.6 (0.69)** | **21.4 / 27.0 (0.79)** | 103.9 / 106.9 |
| open, ms | **88 / 113 (0.78)** [1.05] | **89 / 111 (0.80)** [0.99] | 857 / 807 (1.06) [1.08] |
| open, CPU | **0.68** [1.04] | **0.73** [0.99] | 1.04 [1.02] |
| ingest: CPU; peak RSS | 1.02 [1.00]; **0.85** [0.99] | 0.98 [0.98]; 1.01 [1.06] | **1.06** [0.98]; 0.89 [1.00] |
| the same objects again: CPU; peak RSS | 1.05 [0.99]; 0.83 [0.87] | 1.02 [1.04]; 0.97 [1.01] | 1.00 [0.99]; **1.11** [1.01] |
| random GET in process, p50 us; p99 | **14.9 / 12.7 (1.17)** [0.98]; 1.14 | **15.4 / 14.0 (1.10)** [0.97]; 1.07 | not run |

Set 1, on the engine before the last two changes (raw/holdout.txt): Linux 6.12 and 6.13 whole, a release retained and pruned: heap 0.71, store 0.99, maintenance CPU 1.25 [1.08], but both engines
have two outcomes there (about 50 and 72 s); set 2 (raw/holdout2.txt) gives 0.96. npm icons and TypeScript, below the bound: no run files, stores and heap equal, times within the pin's own spread.
All 93, 36 and 36 read phases returned every object exactly, in every arm.

**Expectations.** Met: 1, 5, 6; 2 for `git` and `linux2`. **Missed:**
- 3, GET: each GET asks twice, and an answer from a run costs two cache misses more: 1.3-2.1 us a GET, without HTTP or signatures, which were not measured.
- 3, ingest on `scale` (1.06): more run lookups for absent digests, and a smaller heap is collected more often.
- 2 on `scale`: the pin has runs there too, and the journal dominates the open.
- 4: `git` grew by 0.6% (allowed 0.2%): 10.6 bytes for each record in a run, which the pin keeps in memory only. `scale` met it (-11%).
- Peak RSS of the re-put on `scale` was 1.16, 1.03 and 1.11 in three runs: mapped index pages count as the process's; they are clean and can be dropped.

## Limits
- Stores below 131072 records are unchanged. Between that and 1 Mi records, the pin's lookups are faster and its heap and opens larger; `ZEROS3_LOCATOR_RESIDENT=1048576` keeps them.
- **Cold random lookups read 1.7 times the bytes** (6.1 against 3.6 KB) until the references, 8 bytes a record, are cached; cold lookups in write order read 0.38 (raw/cold.txt).
- An entry the headers cannot restore (a compressed format 2 record whose digest bytes 8-31 are damaged) is not found until the pack is repaired. The pin's runs held a second copy of it.
- One host, no memory limit imposed, no store past 3M records; sizes scale by construction, times were not measured there. Packs beyond 16384 are read instead of mapped.

## Tried and not kept
Finding a spilled record's entry by binary search in the mapped index (set 1: ingest CPU +8%, peak RSS +16%); fan-in 8 at the lower bound (6 runs, absent lookups 400 against 144 ns);
a bound of 65536 (nothing gained). dot's compact bucket bounds (20% of 2.5 bytes a record) and merged tags were not tried again: runs are few now.

## For DF171
- Tests: raw/tests.txt. Planted defects: raw/defects.txt. New tests need costs; the source map and producer sums are stale by assignment.
- Changed signatures: `locRunLevel.rows` and `runFind` take the snapshot (rows of retired packs are not resolved); `locIndex.find` and `dupsOf` no longer answer for runs, ask `packState`.
- **Any code that removes or replaces a pack file must go through `packFDCache.unlinked`** (all does), or its index stays mapped. `primaries` yields in pack order when there are runs.
- DF168: moving records between packs changes nothing here. A pack rewritten under the same id is safe. DF170: use `bestMany`, which overlaps the cache misses.
