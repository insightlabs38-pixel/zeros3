# DF42 method

- **Phase A (development data).** DF33's h-bin/h-ver families and DF41's h41 families (esw-wasm, sass-js, rsp-node;
  both already viewed by earlier batches, so development inputs only), built once as CDC stores by `df33Build`,
  then `zeros3 authority optimize -apply` (lane `opt`, incumbent CLI). The DF36 signed panel ran on them as a
  smoke check (`raw/phaseA/df36panel-*`).
- **Route attribution** (`code/zeros3_df42attr_test.go`): each object and retained version is classified by its
  authority record (cdc, pin, rep, xd, zw12, zw3, zn7; `hist-` = non-current) and read whole once (SHA-256 against
  the manifest = the oracle). Cells: random r4k/r64k/r1m/whole after 100 warm-up reads; r4k-cold with every serving
  cache purged per read; hot4k (8 fixed 256 KiB regions); seq64k (consecutive 64 KiB requests = a history scan as
  ranges). Every returned range is compared with the oracle. CPU is process rusage (user+sys) per read, allocation
  from MemStats; `-test.cpuprofile`-style pprof per cell with DF42_PROFDIR.
- **A/B discipline.** Incumbent binary from a worktree at 0b19341d with the same harness file; candidate from the
  working tree. One process per (store, arm, rep); order alternated per rep; nothing else running on the host
  during timing (the DF36 panel and test suites were run outside timing windows).
- **Correctness.** `zeros3_df42_test.go`: compiled form vs decoder for every frame of XD, primed (dictionary) and
  residual chains at random windows and batch sizes; served reads vs the bytes put and vs the uncached reader;
  admission, bounds, LRU, purge, sighting and scan-history bounds; leader failure isolation and coalescing;
  key identity; deep verify with a warm cache on a rotten envelope; 8 source mutants killed (`code/mutants.py`).
