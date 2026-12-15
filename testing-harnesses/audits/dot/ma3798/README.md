# MA3798: late exception lookups held

With native compiler and PE binaries, moving the map check after
canonical-target recognition cut lookups 24–26% on the compiler and
18% on PE, keeping all real protected exceptions, exact bytes, and
unchanged allocations. Normal and race both passed.

Across five ordinary pairs the candidate only beat both stocks 2/5
in each compiler case and 1/5 in each PE case. This is a real reduction
in work, not a dependable latency improvement; no patch promoted.
MA3824 compares window exclusion and sparse ordered lookup next, with
the safe cursor bound at monotonic instruction starts rather than slots.
