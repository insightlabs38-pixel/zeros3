# MA2580: check actual process peak for optional COVER scratch

MA2576's repeatable allocation savings do not establish lower
resident memory; the builder retains about 5 MiB in either
successful reused-workspace run while live. Run a fresh process
per native CMake pack batch, with native duplicate stock groups,
same executable and exact ordered complete-pack digests. Compare
the normal study limit with a 128 MiB Go soft limit. Do not
automatically enable scratch on a pressure regression.

All 18 independent runs produced the same ordered complete-pack
digest. At the 3,000 MiB Go soft limit, the two stock peak medians
were 181.9 and 182.7 MiB versus 165.0 MiB with reuse. Every
candidate run was below every stock run in this lane. At the
128 MiB Go soft limit, the medians were about 150.0 MiB in all
three arms; no resident-memory benefit or regression is established
there. Cumulative allocation still fell by ~52 MB. The 128 MiB
setting is only a Go GC target, not a process cap.
