# MA2588: charge the next ordinary file before admitting it

The prior directory admission tested the bytes already in a
window, then added the next file. The prospective guard splits
before an ordinary file would exceed the bound. A source larger
than the nominal window budget takes the existing per-file path
by itself. Preserve discovery order and progress, missing-file
results, source recheck and preconditions. This is a logical
source-byte cap for ordinary windows, not an RSS promise for
active stages or for the explicit single-file path.

Compare actual stat results (including missing, zero, exact
boundary and oversized files) under a smaller injected unit
bound; check real signed window, fallback and mutation paths.
Start over MA2587 to preserve the per-file scan-size guard.

Four focused and two targeted race groups passed. The synthetic
stat fixture admitted all ten paths in original order at both
widths, preserved the sole missing-file result, and kept the
oversized readable file alone while the exact-budget file
stayed eligible for a native window. The signed per-file
equivalence and ordinary mutation/fallback controls passed.
MA2590 tests the combined changes with an actual above-64-MiB
source. No authority or protocol-format change.
