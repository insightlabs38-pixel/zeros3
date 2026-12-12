# MA1822: one locator merge arena for primaries and duplicates

Test-only DF79 memory-level merge pilot. Write primaries from the front of the new arena and duplicates from the back, reverse the latter to recover exact run order, and shrink only real slack from discarded rows. Capacity-limit both published views. No change to input levels, primary selection, duplicate precedence, retirement predicate, lookup table or Bloom filter output. Five paired runs with exact record/filter equality and a genuine retired-run control.

| 4 × 32,768 records | Incumbent cloned bytes allocated | Arena | Median time old → new |
|---|---:|---:|---:|
| Disjoint | 7.25 MB | 7.25 MB | 7.60→7.57 ms |
| 50% reused digest stream | 25.08 MB | 7.06 MB | 11.56→7.84 ms |
| 95% reused | 36.72 MB | 6.94 MB | 13.25→8.67 ms |
| 95%, two runs retired | 17.22 MB | 10.35 MB | 10.41→9.25 ms |

The 4,096/disjoint control did not improve. A real locator publication/repack holdout follows before recommending the arena. These are measured allocations in the helper, not a whole ingest or maintenance result. Scope prototype to in-memory levels; persisted locators retain the incumbent interpretation.

Reproduce on disposable pinned DF79 with the generator, gofmt and `go test -short -v -count=1 -run '^TestMA1822LocatorSingleArena$'`.
