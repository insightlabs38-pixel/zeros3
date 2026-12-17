# MA4626: exact consumed inventory with reusable verification scratch

Independently qualify the MA4600 exact-stream binding and MA4598 local
file copy/hash scratch under one producer stamp. The candidate retains
the existing head rechecks, recorded inventory length and digest, all
file SHA-256 checks, and full remote object proofs. No wire,
acknowledgment, cache or remote operations change.

Two exact scratch and inventory-binding checks, plus nine existing
DF119/DF38 groups, passed normally and under race. Both Linux builds
and exact forward/inverse matched. The independent 513-file allocation
control was 4.16→0.495 MB; the composed focused check allocated about
0.539 MB. No reliable timing or full backup I/O claim.
