# MA246 complete: object diff does not need sorted identity metadata

**Selected ordinary DF46 overlay.** The diff already compares metadata separately and uses only the identity SHA and logical size. Decode the same optional SHA directly; preserve ordered-chunk fallback for absent/invalid SHA and every reuse/divergence metric. No touch to replication identity, network or stored format.

294 paired reads: actual CDC geometry from two closed revisions and six controlled geometries, plus 4,096 generated descriptor pairs and exact result comparisons. In the 4,096-tag stress case, locally prepared diff used 396,880→3,664 B and paired wall .086× versus .989× A/A. Other fixtures without tags generally saw no allocation change. This is local comparison cost, not signed CLI latency.

A second mechanism, tagged one-map accounting, was rejected: it saved allocations on repeated inputs (2.62→.66 MB) but used 3.28 MB against 1.31 MB on disjoint and 4.59 MB against 1.86 MB on skewed input. Do not promote without a more robust memory bound. Exact patch passed 19 native and 18 race tests, including loopback signed diff, and standalone build/vet.
