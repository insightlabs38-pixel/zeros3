# MA1815: qualified private descriptors for exclusively locked raw repack

Standalone patch pinned to DF79 commit `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Only the real exclusive offline repack wrapper opts in. Raw, hot, non-reconstruction staging uses a private existing reference-counted descriptor cache capped at 16 and honors the cache-off setting. Reads still check headers and hashes, output packs are still validated, and the private cache closes before source retirement. Nothing changes in the online, warm/cold, ordinary serving, or other repack paths.

The MA1811/MA1812 native experiments measured lower allocations on a 32,768-record pack and a 24-pack official-Go-source holdout. Qualification drove the actual exclusive wrapper with descriptor capacity 0 and 16: both retired 24 native source packs, produced three replacements of the same total 11,261,548 bytes, carried 7,023 records, and restored identical signed ranges. Six focused tests, five race checks, exact zero-fuzz apply and Linux amd64/arm64 builds passed. Producer sums unchanged, source stamp regenerated only.

Use the MA1812 fixture recipe to run the holdout. This is not a claim for compressed, remote, online or simultaneous writer workloads.
