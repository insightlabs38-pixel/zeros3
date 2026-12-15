# MA4000: clean managed-spool index trim

Pristine DF110/111, one producer stamp. After successful first
spill, subsequent runs need only 4,096 index slots. The native
50,000-record stable-order fixture reduced retained index
capacity from 18,432 to 4,096 entries at the transition.
Separate earlier MA3986 measured 1,120,656 to 196,608 charged
backing bytes on a different index-heavy geometry, not RSS.

Four ordinary and three race suites passed, including DEX/CLR
managed fixture spill and full lifecycle. Linux amd64/arm64
and exact forward/inverse verified. No earlier spill gate, disk
format, or durability change. Restricted to index lifetime.
