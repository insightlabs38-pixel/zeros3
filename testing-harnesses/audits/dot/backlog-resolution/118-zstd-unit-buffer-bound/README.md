# DF112: bound the per-member Zstd unit read buffer
Independent source patch initially measured on DF135 (6a8f18084021014b79f5b379c56c77554baa746e), then individually replayed, derived, and focused on exact DF139 (8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c). No earlier independent changes included.

An exact replay of an already in-memory unit stream allocated a 64 KiB bufio reader even when the entire remaining input was far smaller. For direct bytes.Reader only, size that buffer to remaining bytes, clamped to 16 B–64 KiB; leave general stream behavior, exact replay state, limits and hash checks unchanged. Unit 117's duplicate analysis change is not present in either arm.

Using actual native RocksDict producer SSTs from unit 117, measured per whole or selected range replay in four independent DF135 processes. Native recipe identity, encoded input hash, decoded contents and the requested exact original bytes remain equal.

| Genuine Zstd workload | Stock total allocation | Candidate | Reduction |
|---|---:|---:|---:|
| source4k whole | 260.894 MB | 155.457 MB | 40.4% |
| logs4k whole | 27.007 MB | 14.949 MB | 44.7% |
| logs4k selected ranges | 0.966 MB | 0.579 MB | 40.1% |
| source16k whole | 141.553 MB | 118.758 MB | 16.1% |

Allocation counters are totals, not live heap. Timings varied across runs; claim allocation reduction, not a uniform speedup. Non-Zstd controls retain the same behavior. All six actual tables pass focused whole/range in independent DF139 ordinary/outer-retire runs. Three genuine Zstd 1.5.7 standalone producer inputs exercise direct bytes.Reader versus generic stream independently; exact replay and compiled producer identity pass. Selected small SST passes race qualification; standalone tests pass both focused ordinary and outer-retire runs. No full authority gate claimed; no assertion weakened.

Reproduce with unit 117's pinned SST acquisition/producer, same fixtures, Go 1.27, and TestBacklogSST118 plus TestBacklogZS118Standalone. Standalone inputs were produced using official zstd 1.5.7; source and compressed fixture hashes are preserved, and ZEROS3_ZS118_ROOT selects their location. changes.patch is independently replayable against pristine exact DF139 and derived-owner.patch holds only regenerated bookkeeping. No cumulative work.
