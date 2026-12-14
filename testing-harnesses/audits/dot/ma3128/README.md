# MA3128 · Hold the archive lookup lock change

Compared the mutex-preserving MA3122 patch with the same lookup on
a pinned namespace generation. Forty-eight paired arms included
4,608 exact signed historical descriptions and 1,008 ordinary
writes, with concurrent consolidation, and all checks passed.

The shorter lock did not improve p95 consistently. With the default
32 MiB page cache at 768 versions, the paired read p95 ratio was
1.25 and write p95 1.32 against the reference. The identical A/A
ratios were 1.28 and 1.01 respectively, so the read effect is not
resolved from noise. At 768 versions with cache disabled, the pinned
read p95 was slower in all four pairs; A/A was noisy there too.
Short histories were mixed. These figures are local observations,
not stable production regression multipliers.

Keep MA3122's lock unchanged. The native generation lifetime proof
(MA3110) remains valid, but proves safety, not a latency win. No
production concurrency or timeout policy is changed here.
