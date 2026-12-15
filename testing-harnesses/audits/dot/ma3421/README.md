# MA3421: sealed canonical graph identity comparison
Replaces two temporary allocated hex strings with the same exact
lowercase text comparison from stack scratch. No digest format or
legacy decoding change. Pinned to DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.

Native six ordinary/five runtime race groups, 1,536 exact cases,
representation and authority/full-scan/snapshot oracles, damage
checks, concurrent authority, both Linux builds and inverse passed.
[MA3417](../ma3417/README.md) priced only the two comparisons:
128 → 0 B, two → zero allocations, 85 → 45 ns median. No whole
reachability or verification speed claim.
