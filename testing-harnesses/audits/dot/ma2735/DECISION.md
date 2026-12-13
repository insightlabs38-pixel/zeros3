# MA2735 gates

Replace the nested snapshot scan in the online swap lock window, not
retirement/pin/lease rules. The index order or multiplicity may differ;
the exact derived gone bitmap and retirement flags must not. Explicitly
cover current pack positions that do not match carry-time indices,
duplicate ID across tiers, already gone indices, canceled retirements,
and unrelated pending jobs. Exercise actual wide online rewrite, prune,
reopen and deep verify; retain existing reader/pin/PUT race tests. A
microbenchmark is the lock bookkeeping alone, not end-to-end wait or
foreground p99. Keep separate from MA2729, without a default change unless
a wider full-cycle comparison supports it.
