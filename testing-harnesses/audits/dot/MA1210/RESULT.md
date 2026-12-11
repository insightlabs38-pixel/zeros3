# MA1210: whole-only budget gate keeps the large-cache result

**Advance a conservative standalone candidate.** Six alternating
repeats on raw physical bundle layouts from curl, Pingora and SQLite,
stock, unconditional zero-gap union and a whole-reader idle/headroom
guard. All 648 signed responses exact; unbundled and partial controls
never took the guarded grouping path.

At 64 MiB the guard produced 11 → 4, 7 → 1 and 7 → 1 median GETs on
whole curl, Pingora and SQLite, respectively, with exact paired wire
bytes. Every bundled whole arm at 2 MiB rejected grouping before
dispatch. Baseline versus guarded fallback counters still varied at
this tight setting even though the guard never issued a joined request;
do not claim observed I/O equality on those workloads. Unconditional
joining increased some low-budget transfer counts (up to 442,368
extra bytes on curl). Use an early bypass below the normal ahead-window
capacity, then an idle/headroom check for larger budgets.

No morphology, slot or parser formats change. Requalify a clean
candidate with delayed/active overlap and 2/8/64 MiB controls; do not
expand to partial reads on this evidence.
