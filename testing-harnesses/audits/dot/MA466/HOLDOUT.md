# MA466: native whole and dictionary-backed ranges
**Good primarily for dictionary-heavy shapes.** The exact whole-file and page-range proof now includes PyArrow with different row-group partitioning and three DuckDB codec variants, as well as a prior Snappy control. Five fixtures, A/B and B/A, one worker for timed replay. No compressed bytes changed.

| Whole native parse/replay | Allocated bytes, stock → reuse |
|---|---:|
| PyArrow Snappy V1 | 4,966,296 → 4,065,078 |
| PyArrow row groups of 500 | 4,828,936 → 3,841,077 |
| DuckDB None | 1,571,118 → 1,568,925 |
| DuckDB Snappy | 2,881,282 → 2,879,090 |
| DuckDB Zstd V1 | 39,233,497 → 39,231,305 |

Both dictionary-heavy files allocated 18–20% fewer bytes on whole replay and about 22% fewer bytes over the selected 4 KiB dictionary-backed ranges in the panel. Their whole time improved in both orders. The smaller-row-group sparse panel improved ~26% in both orders; the old Snappy sparse timing is mixed. The DuckDB cases each infer just two dictionaries in this test and save only about 2.2 kB over a full file, with mixed sparse timing.

[Rebuild the same fixture corpus](../PARQUET_QUEUE.md); use the same source pair from README.md, ma466_replay_effects_test.go and rename heldout-fixture-helper.go.txt to ma465_parquet_finish_test.go within the isolated package in place of the initial case list. `go test -run '^TestMA466ReplayEffects$' -v -count=1` then `go test -run '^$' -bench '^BenchmarkMA466ReplayEffects' -cpu=1 -benchmem -benchtime=100ms -count=2` in matched opposite orders. Forward qualification on current selected source is separate.
