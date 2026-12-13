# DF89/DF90 bundle and projection follow-up

The [sealed stack](DF89-90-AUDIT-HANDOFF.md) ends at MA2682
(`f49307ea…`). Apply one add-on to that exact blob; do not concatenate
their generated source-map or producer-stamp hunks to combine branches.

- [MA2700](ma2700/README.md) combines the four selected bundle
  changes on MA2682. Exact engine `c46912a3…`; 140 focused checks,
  ten race checks and both Linux builds passed (three scale skips).
  It is an alternative add-on to the sealed stack, not a merge.
- [MA2695](ma2695/README.md) qualifies the typed cold projection add-on.
  Six focused and six race checks plus both Linux builds. With digest
  scratch in both controls, cold local projection fell from 27.91 to
  21.08 ms on the dense 4,251-row cohort. MA2689 isolates all three
  mechanisms from the unmodified starting point.
- [MA2704](ma2704/README.md) adds the exact small-leaf multiset change
  on top of MA2695. Engine `d4349155…`; seven focused and seven race
  checks, both Linux builds, and the actual older and dense peers.
- [MA2707](ma2707/README.md) adds export scratch, lazy compressors,
  and guarded sorting on top of MA2700. Engine `1cf4fcae…`; 12 focused
  checks, 9 race checks, and both Linux builds. Paired CLI timing is separate.
- [MA2692](ma2692/README.md) removes intermediate hex refs from verified
  binary manifests. On the wide compact fixture, 5.69 to 2.62 ms and
  7.91 to 5.74 MB allocated. JSON remains the existing one-pass path.
- [MA2693](ma2693/README.md) keeps private scratch and typed manifest
  rows in the export planner/writer. Packed curl manifest work fell
  from 2.85 to 1.27 ms, 891 to 441 KB allocated. Same exact section bytes.
- [MA2690](ma2690/README.md) reuses the checked delta inventory bitmap
  rather than walking the target and base twice. 16 real export
  combinations reproduced exactly; the large classifier allocation
  went from 512 to 64 KiB.

Keep the distinctions: these are isolated phase timings, not general
replication/export throughput. [LR788](lr788/README.md) found no useful
zero-gap pack coalescing at the current window. [MA2694](ma2694/README.md)
showed promising digest-prefix sorting, with shared-prefix controls
still too slow for an unconditional change. [LR789](lr789/README.md)
separates byte and read-count goals in offline verification planning.

## Reproduce

Use a Linux amd64 checkout and Go 1.27 for native qualification. Obtain
the named [curl release](https://curl.se/download/curl-8.24.0.tar.gz) and
[CMake release](https://codeload.github.com/Kitware/CMake/tar.gz/refs/tags/v4.3.6)
archives, preserving their fixture names. The script checks their SHA-256.
It stages everything in a disposable directory and does not write Git refs.
The checkout must contain the pinned owner and pre-projection commits;
there is no need to switch branches.

    bash QUALIFY-DF89-90.sh /path/to/zeros3 /path/to/archives sealed

Use `bundle` for MA2700, `cold` for MA2695, `projection` for MA2704,
or `--source-only` with the exact owner engine
to verify patches without any Go builds. The individual batch receipts
retain the exact comparison commands and experimental limits.

The portable source check reproduced all four published engine hashes.
Separate native receipts cover their tests and builds.

The portable runner's sealed mode also passed 11 focused tests using
materialized exact input files, including both actual compatibility peers.
