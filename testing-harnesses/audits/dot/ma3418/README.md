# MA3418: full warm reopen allocation holdout

One physical store, 8,448 verified units, six interleaved pairs of eight
whole shared opens per build mode. Median per-open cumulative allocation
23.53 → 22.64 MB (3.8% less); allocation count about 44,307 → 35,861
(19% less). All six allocation pairs agreed. Wall time was mixed and
included a stock outlier. No speed or physical-I/O claim.
Independent race run at 2,112 units confirmed exact signed responses
and unchanged published-prefix state. No file format, read, or HMAC
change. The clean standalone implementation is MA3416.
