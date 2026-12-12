# LR633: default offload is a negative control for grouped reads

The historic-version holdout stores parts of decompressed release
tarballs under the same part keys over four versions. Uses the
same pinned upstream tarballs as LR631. No offload cohort override
and no change to default object sizes.

| Family | Physical packs offloaded | Bundles | Signed recall GETs |
| --- | ---: | ---: | ---: |
| curl | 57 | 0 | 57 |
| nginx | 19 | 0 | 19 |
| zstd | 20 | 0 | 20 |

Stock and candidate downloaded exactly the same bytes and
requests at both zero and 15 ms added range delay. Every candidate
pack matched the stock file, and every live source piece read back
exactly. This result limits MA1991 to workloads that already
produce bundles; it does not show a default recall speedup or a
change to recommended offload knobs.

A separate small-PUT trial packed the image's data and manifests
together. Stock kept that pack locally; those runs cannot be used
to compare recall. The qualified fixture here instead uses medium
tar slices and exercises actual default pack offload.

Reproduce with the pinned DF79 Go package, this test and LR629's
shared test helper. Set LR631_CORPUS to the twelve tarballs in
LR631/source-sha256.txt and run the TestLR633DefaultCohortRecall
target once. No external credentials or production store used.
