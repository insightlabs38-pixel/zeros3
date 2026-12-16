# MA4318: natural content placement did not admit LIST batch reads

Used the real bytes and key names from pinned curl (4,574 regular
files, 22.66 MB) and nginx (500, 7.56 MB), with original release
tar insertion order and independent deterministic shuffling.
Existing sealing yields two hot pack files for curl, one for
nginx. Compare two prefixes, real first/continuation pages, and
three arms from MA4314 under ordinary/race.

Zero batches, zero batched reads, zero batched bytes in every arm
and all 144 test cells. Responses and cursors were byte-identical.
Full probing raised median process CPU in all eight native shapes.
Original-order curl root: 4.037 → 4.459 ms; nginx root:
2.063 → 2.425 ms. The guard reduced wasted work (4.217 and
2.089 ms), but had no useful I/O to perform here.
This is physical layout evidence despite warm local paging, not
a production prevalence estimate. No default. MA4326 inspects
whether placement eligibility or actual record gaps explain it.
