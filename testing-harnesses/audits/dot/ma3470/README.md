# MA3470: pass-owned pricing codec, correctness exact; timing held
Both exact DF104/105 native lanes retained identical dry delta plans,
bases, byte estimates and signed source readbacks. Equal codec bytes
across mixed random/compressible states; current-storage stayed nil;
ordinary and race also exercised applied plan replay and corrupt
cache handling. This does not qualify a production patch yet.

Four interleaved release-family pairs (normal, default test heap):
- curl (120 objects, 51 broad ranks): constructors 113 -> 1;
  median allocation 270.0 -> 153.3 MB; improved 4/4.
- CMake (33 objects, no broad rank): constructors 17 -> 1;
  allocation 49.1 -> 30.1 MB; improved 3/4.
- Curl wall medians 494 -> 731 ms, CPU 595 -> 855 ms (both 1/4
  favorable). The two large slowdowns occurred in stock-first pairs.
  CMake wall 74.8 -> 77.6 ms; CPU 90.6 -> 90.1 ms, split 2/4.

Hold default at present. MA3476 includes independent stock repeat,
balanced positions, process CPU and GC measurements, and two heap
limits. No speedup or retained-memory reduction inferred from
cumulative allocations.
