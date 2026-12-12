# MA2359: persisted locator boundaries for targeted manifest retention

64 sealed real packs, 65,536 unique digests with controlled duplicate copies, compared fully resident versus eight on-disk locator runs. Mark the same binary liveness with 0, 64, 4,096, or 32,768 of these records labeled as manifests. These are synthetic metadata densities over native packs, not a real namespace profile. Every strategy returns the exact same set of retained pack IDs. Measure isolated retention decision, not full offload.

On eight persisted runs, point and batch lookup took around 0.03 ms for 64 manifests versus 16–19 ms for full usage, and 1.2–1.4 ms versus 17–20 ms at 4,096. At 32,768, both targeted methods allocated nearly 2× as many bytes with over 900× the allocation count; point lookup had a ~129 ms sampled CPU outlier versus a ~26 ms control maximum. A metadata-only sequential sweep used 21–23% less median CPU than full usage in that dense lane without doubling allocation. Resident targeted lookups did not show the persisted allocation amplification.

Do not extend MA2357's simple binary patch with unconditional targeted lookup. Validate a conservative sparse-only branch on a real large journal/store and retain the original exact full-scan fallback until that passes. Reproduce with `bash ma2359/run.sh`.
