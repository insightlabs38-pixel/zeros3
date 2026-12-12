# MA1707: Binary maintenance observers on DF77/78

Base: `6f3505b4ce112793e6ea6245bd2485b0f8933416`. Apply the included patch at the repository root with `patch --fuzz=0 -p1`. It is an independent patch against the pinned engine.

- Tier status reuses already verified live digests for pack accounting. The loose directory walk still counts and sizes every file; it drops membership classification because neither the live nor dead subtotal is used by this report.
- Locality compaction still walks the same ranked roots in the same order. It avoids converting the completed observed scan back into a discarded textual report. No new layout or tiering default.
- [MA1706](../MA1706/) measured allocated bytes at 22.06 to 18.73 MB (loose) and 10.53 to 7.20 MB (packed) for tier status, and 21.69 to 20.99 MB for locality observation. These are complete plan measurements under controlled workloads, not end-to-end throughput or storage reductions.
- Six focused incumbent checks, the corrected loose fixture, and six targeted race checks passed. The race fixture exercises both loose and packed stores; the original loose assertion incorrectly assumed exactly one CDC chunk per object. Ordinary producer check and Linux amd64/arm64 builds passed. The patch reproduces the tested source with zero fuzz; only the producer source stamp changed.
