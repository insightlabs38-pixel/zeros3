# MA1053: page width at fixed memory on native packed proofs

Hold. In indexed windowed-v3 data, compare 16/32/64/128 KiB page views at the same 2 MiB per-view byte budget. Actual instrumented path is packed full authority proof, not S3's separately optimized serving context. Verified full and signed 4 KiB reads alongside all 45 proofs.

- At 16 KiB pages, logical proof base fetches fell 2.5% Git and 13.2% libarchive, with random edit unchanged. The actual local pack ReadAt calls and returned bytes were identical across all five modes on all three fixtures: the proof's authenticated piece cache absorbed every change.
- No consistent allocation reduction; packed proof timing was mixed. Do not retune the page size just for logical counters.
- Initial signed test confirmed whole S3 GET does not hit the ordinary page-view branch; re-scoped measurement to actual authProve instead of misattributing serving traffic. Signed handling, proof integrity and packed layout left unchanged.
