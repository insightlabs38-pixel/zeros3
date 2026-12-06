# MA197 complete: exact short-bucket persisted locator search

For at most 12 sorted uint16 tags, count tags strictly below the query using
unsigned subtraction to obtain the exact lower bound. For longer buckets keep
the existing binary search. The matching span and all full-digest, on-disk
row, pack liveness and fallback verification are unchanged. Format and RAM
are unchanged. Early-stop linear and a four-lane accumulator were useful
controls but had weaker crossover than the chosen count.

Two independent seeds, 16K–1M rows and 0/2/20/100% existing queried digests:
at 1M rows, isolated all-absent went 34.68→27.50 and 36.11→29.80 ns; pure
hits went 40.16→33.76 and 38.34→30.46 ns. Every timed span was checked against
the stock function. The full uint16 oracle exhaustively checks empty, short,
long, repeated and dispatch-boundary buckets.

**Native:** four persisted runs, 1,048,576 rows, real ext4, warm OS page cache,
both exact single and eight-way-batched calls. Initial P2 panel had an
unbalanced first writable open; the follow-up uses shared opens on prebuilt
immutable runs. P2 confirmation still showed 100%-hit variability (up to +9%
on one median) despite identical row reads. A third pin-to-one-core panel
rotated both binaries and a hardlinked A/A alias in all six orders (30
samples/label). With the default cache and 2% hits, scalar base and alias
206.6/189.2→179.6 ns, batch 207.5/205.6→170.6 ns; with cache disabled,
189.7/194.2→170.3 and 227.9/229.0→188.5 ns. With every query a hit and cache
disabled, scalar 701.4/728.2→685.4 ns and batch 752.2/686.9→682.4 ns.
The isolated gain and calibrated mixed-path result support selection, not a
general service-latency claim. Exact native sums and row counts agreed; no
extra allocations were introduced by the span change.

Exact source: `3fe29d8818ff62e40729603e8a0e4f486bd196931c6b78bf7d55e108f23bf934`.

**Qualification:** DF21 differential, stale-pack and lifecycle plus FB03
collision and exact MA197 boundary oracle under the race detector (49.849 s).
Standalone zero-dependency build and single-file vet passed. Patch reapplied
byte-identically to the previous selected SHA.
