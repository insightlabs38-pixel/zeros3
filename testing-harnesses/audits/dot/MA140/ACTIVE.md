# MA140 active: actual online repack with smaller adaptive windows

Native LR85 stage tests justify a portable candidate. Compare legacy staging geometry, adaptive-only 16 rows, and adaptive-only 16 rows with a 2 MiB logical limit. Keep original 64 rows/8 MiB for the unpaced, fixed-delay and offline paths. Launch from the preferred MA139 source, not the LR85 research diffs.

The smoke fixture writes distinct public-asset slices as stock loose objects, compacts them raw, then powers actual maintainOnline publication under authenticated, byte-checked read/write work. Run with ZEROS3_DIRECT_PACK_MIB=0 and ZEROS3_SMALL_OBJECT_STORAGE=off, plus ZEROS3_MAINT_WORKERS=2. The experiment explicitly gives RecompressRaw a 128 MiB source-byte budget. Source acquisition and local filesystem are controlled; no attempt is made to time real cloud SSDs.

Decision rule: check actual stage execution and byte-exact stage results, read/write correctness, bounded cancellation/duty and no offline geometry changes. Record both complete-milestone foreground tails and background costs rather than importing LR85's isolated timings. Keep any patch not meeting those tests as a separate alternative.
