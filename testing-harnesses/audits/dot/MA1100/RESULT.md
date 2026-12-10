# MA1100: concurrent cold compact metadata is safe; filling together is not a broad default

Twelve simultaneous valid signed requests per wave, 864 reads over one-, two-, and four-root cold and warm patterns, repeated under race. Verified exact output, existing shared cache cap, independent verification, and no retained flight entries. The bounded pending table never exceeded one leader per measured distinct root.

In the one-root cold wave, coalescing reduced median initial parses from two to one, with eleven waiters and modest total CPU improvement (0.185× versus uncached, direct compact alone 0.208×). Two- and four-root waves had little duplicate work in the direct path and timing was mixed; some warm comparisons are indistinguishable. A synchronization layer is not needed for the first compact serving candidate. Keep this reproducible experiment for workloads with observed larger cold bursts.
