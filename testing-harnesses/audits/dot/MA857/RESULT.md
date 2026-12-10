# MA857: native Parquet parses twice, but narrow-fixture timing is mixed
Instrumented actual native exact-range reconstruction over the stamped MA854 basis, not SQL scans. Four rotated modes, seven rounds per layout, **2,688 4 KiB-class exact routed reads** across six fixtures. All preserve representation identity and checks.
- Presizing the concatenated recipe alone saved at most **4.7%** allocated bytes and was not consistently faster.
- Reusing the already-validated typed parse cut allocation by **1.1–14.3%**, but CPU ratios were .920/.935 on the two Snappy files, 1.320 on the 92-segment row-group case and 1.186 on one Zstd fixture. The combined variant did not clear the timing gate either.
- HOLD deployment. Retry the slower narrow cases and pull in valid wider inputs; unusually large shape-dependent latency changes must not be promoted as a direct result of an allocation reduction. No cross-request cache or validation change proposed.
[Native receipts](raw/matrix.log), [fixture checksums](raw/fixtures.txt), and [paired summary](raw/summary.txt).
