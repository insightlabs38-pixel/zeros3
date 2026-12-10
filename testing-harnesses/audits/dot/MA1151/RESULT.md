# MA1151: varied SST tables also move a real cache-fit threshold

10,080 exact ordinary native signed ranges. Replaced only the two main SSTs in MA1148 with the pinned nonuniform RocksDB flush tables from MA1149; kept the other real structured fixtures and roots, same policy and counterbalanced traces. Zero fallbacks and deep Verify.

- **2.75 MiB metadata cap:** stock Parquet/SST/root hits 0/0/0; compact 51/51/60. Paired median allocated bytes 0.417× and CPU 0.456×, all pairs improved. This is the varied trailer holdout, not the favorable uniform SstFileWriter case.
- **2.5 MiB:** both modes still thrash with zero hits and median allocation 1.025×. **3–4 MiB:** both already have 51/51/60; allocation near parity. Under full residency the charged bytes fall 3,131,480→2,866,936 (−264,544 B, −8.4%), not a process-memory or disk claim.
- Keep the narrower memory representation as a candidate, not a universal speedup or a default cap change. MA1150 isolates the clean executable artifact; MA1149 independently covers exact varied wrapper reconstruction and race.
