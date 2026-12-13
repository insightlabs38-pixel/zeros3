# LR783: snapshot pages already have key-defined boundaries

The DF89 follow-up describes fixed-count splits. On the integrated
DF89/DF90 pin, `buildSnapshotPages` uses `metadataTreeBuilder.cut`:
after a 4 KiB byte threshold, an HMAC of the row key selects the boundary.
That already gives locality for inserted/deleted keys. Dolt's
[August 2026 walkthrough](https://www.dolthub.com/blog/2026-08-10-prolly-tree-visualizer/)
and its [storage-engine documentation](https://www.dolthub.com/docs/architecture/storage-engine/prolly-tree/)
make the separate roles of key anchors and size policy clear.

The model uses exact page framing/prefix compression for canonical IDs
and one content type, with real archive filenames/sizes and synthetic
manifest IDs. Compare two deterministic metadata keys, three pinned
archives, six leaf settings and four 1% edit shapes (144 cases).
Same-size modifications changed exactly the leaves containing them
in every run. Re-anchoring cannot avoid that occupancy cost.

On CMake's 29,126 paths the current policy rewrote 45% of leaves for
scattered overwrites and about 1.2% for clustered overwrites or a sorted
head insertion. The fixed-count control rewrote 100% after that insertion.
Halving the threshold and doubling anchor frequency reduced projected
page writes after scattered overwrites from 1,792 to 1,168 KiB (4 KiB
allocation units), but doubled the scan from 476 to 962 pages and did not
help clustered writes. Curl and nginx reproduced the write/page-count
trade-off. These are estimates, not actual allocated filesystem bytes,
latency, or a store-format recommendation. Reuse intact pages on publish
and tune smaller pages only against real catalog scan and GC costs.

Reproduce with `python3 snapshot-pages.py <cmake.tar.gz> <curl.tar.gz> <nginx.tar.gz>`.
Inputs in `fixtures.sha256`. No production code changed.
