# MA2898 · Native pin decoder isolates two allocation costs

One-piece records came from actual DF91 grouped authority files.
Co-allocating the record and its one piece changed 2→1 allocations
per decode, 8.3% fewer total bytes, and median CPU 0.835× (6/7).
Bounded reservation had no effect here, as expected.

On independent canonical 64- and 512-piece controls, reserving one
validated slice cut allocations 75% and 82% and allocated bytes 47%
and 52%. CPU was 0.642× and 0.544× (7/7). Combining both cut the same
allocations. All forms exercised in these trials decoded with equal
fields, independently writable piece arrays and identical canonical
re-encoding. These are decoder measurements, not signed GET speedups.
Large controls are constructed, not evidence of real-world frequency.

Native replay: `bash ma2898/run.sh`; exact timings in `raw/decode.log.gz`.
Next gate: actual cold decoded records inside signed object reads and
cross-form compatibility before any sealable production patch.
