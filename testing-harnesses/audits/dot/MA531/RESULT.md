# MA531: how much of a reconstructed raw page actually leaves the request?

Selected MA519, 8 real DuckDB/PyArrow files, 1/4/8/64 KiB, 64 spread byte-exact native reads per cell (2,048). Pinned data/representation/recipe hashes and full overlap counts in `raw/census.log`. Price only the unused portion of the final owned plain page buffer already constructed by the decoder, not upstream value materialization, actual allocated heap classes, or CPU. No engine patch in this batch.

- **4 KiB:** median unused bytes 4,125 on each HAR plain width; 1,304 on either small-page Gisette plain width; 8,826 in PyArrow plain (p95 23,663). Compressed Zstd and Snappy controls zero.
- **8 KiB:** 8,250 unused bytes median across three HAR plain widths (same top-level data family), 10,674 in independent PyArrow plain, only 664–1,528 in Gisette. This meets the two-family gate for a bounded candidate.
- Whole-overlap pages should stay on the old writer. For example, Gisette-256 4 KiB hit 170 complete raw pages and 115 partial raw pages in 64 requests. Count by page, not as 285 separate requests.
- Model does not pay for the changed code's branches, copy granularity or rounded allocation classes. [MA532](../MA532/PLAN.md) tests the isolated final copy; no compression, page reconstruction, byte validation or span-planning changes.
