# Held-out plan (written before any family of held.tsv was fetched)

Engine frozen for it: the commit that adds this file. Pin: 63e85fbd. Families: held.tsv, none was used to choose a parameter (development: DF168's vue, k8sapi, charset, cldr, promop, lodash).

1. **Life**: all families in one store, every release kept, DF168's lab with the online optimizer (`LAB_OPT=1`), one release a week, both engines side by side. Reported: store bytes at the end and mean, maintenance
   CPU, bytes written; every object read back, deep verify. A second run per arm if the difference is under 3%.
2. **Reads** of the two stores, engines interleaved, 3 rounds: 4 KiB and 64 KiB at random places, whole objects up to 1 MiB; uniform and Zipf 1.0; caches as a server has them (a) by default and (b) with GOMEMLIMIT=128MiB, which
   leaves 4 MiB for reference pages. Also the first 300 reads of a fresh process, and the pin's store read by the new engine (older packs).
3. **Decode work**: units and pages of the final packs (micro_test).

Expected: (1) store -2 to +1%, maintenance CPU at most +3%; (2b) CPU of 4 KiB reads of objects over 32 KiB at least 20% lower, p50 and p90 not worse; (2a) no row worse than 5%; first 300 reads at most +10%;
(3) at least 3 times fewer bytes decoded for a record over 4 KiB. Older packs: level.
