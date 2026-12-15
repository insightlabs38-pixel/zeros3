# MA3904: physical order reduces dense CAR pack reads
Use the existing physical-set prefetch primitive only on a known
whole CAR batch of exactly the original members. It does not widen
an extent or change serialization order. Same verified pack bytes,
record counts and exact returned bytes in both normal and race.

Cold dense CARv1 read calls 66→40 at identical 2,148,901 B;
CARv2 66→39 at identical 2,148,922 B. Small CAR and separated
128-byte reads remained unchanged; TAR did 64 reads for the dense
case as before. Primed decoded reads touched no source packs.

These are local ReadAt counts on a controlled packed layout, not
remote GETs or measured wall-clock throughput. MA3916 tests real
public archives behind native signed exact reads with clip controls.
Existing order and authentication remain authoritative. Do not
broaden to sparsely discovered sets.
