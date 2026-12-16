# MA4268: detached verified suffix cuts held live heap

Replayed the same frozen Pythia and OLMo authentic restoration records
through stock, full carry, and two suffix-only caps on the same native
machine. Three rotated rounds, 44 signed read cells per arm and round,
with 12 held first-write heap controls per arm and round. Race uses
exact signed bytes and record identities, not timing for selection.

For 512 KiB reads, the 256 KiB suffix reduced CPU by a median 20.4%
across the 12 family/cache/concurrency cells, 30/36 paired wins. The
worst cell was +1.6% CPU, and wall time still ranged from −59.5% to
+26.8%. The full carry's CPU median was −20.0%, with 31/36 wins.
The suffix allocated 13.8–17.0% less than stock. At 32 held writers
with 32 MiB cache, incremental live heap was +4.07 MB against
+8.40 MB for full carry. A 128 KiB cap kept that heap increment to
+1.09 MB but was less reliable: one cell regressed 56.1% CPU and
101.5% wall time. Keep whole, 4 KiB, and 128 KiB outcomes separate.

No default switch. This is a held native AMD64 experiment rather
than cross-build qualification. The layout-level model in geometry.log
estimates about 3.96 MB of detached first-split payload at 32 overlapping
reads per family. It predicts eligibility, not an exact heap measurement.
MA4278 narrows the 256 KiB idea to active top-level signed ranges only,
and avoids retaining data after the last pull or after early close.
