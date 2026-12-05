# ZeroS3 Dot research state

- Status: LR25 complete. Run token 8fad208e01c4093ef9d2f28a retains the campaign lease below.
- Tested baseline: DF38 7a97e801e273c9a56317590a25b14cfd5549bb70, unmodified source 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9.
- Last completed: LR25 exact bitmap rejects ~97% of membership probes without skipping any verified locator row; warm process CPU -15% to -30% on three fresh acquisitions, no file-byte/heap change. Cold point sorting comparison not production-eligible. Six full primary reads, 370 signed responses, normal maintenance, deep verify, race, standalone, and raw controls published.
- Previous: MA35 8558ed5a sparse/dense fast paths; LR24 f1f75a7e local pack granularity.
- Next: MA36 verified run stream allocation and copy costs. Preserve full row checks and fallback; compare per-row scratch allocation, block I/O and sizing of buffers for small persisted levels. LR25 measured 9.51 MB and 140,109 allocations per 131,072-primary scan.
- Heartbeat: 2026-12-05T00:42:07Z. Lease until: 2026-12-05T01:27:07Z.
