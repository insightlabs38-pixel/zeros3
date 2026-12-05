# ZeroS3 Dot research state

- MA45 ACTIVE, owner `588c9923f7510296e18d1df988d04a17`, lease through 2026-12-05T07:41:38Z.
- Base a87a40f288f58495b4ec8049522ff31cd2fb4d43, exact rows 81497–82284; last closed LR31 1a761fe59fcb682c3d3e0301dc5f5a0fddfd2f70. DF40 active.
- Next: exact native replay/copy/residual/extent differential, separate program/window cache lanes, and whole-only digest construction against unchanged range and grouped lifecycle.

- Five independent changes pass 1,316 exact replay and base-read trace checks each, cache eviction/flight, and ordinary short-read failure. Sampled CPU screens preserve both useful effects and rejected/uncertain controls. Next: native cached cursor, true ZW2/ZW3 digest lifetime and signed operations, followed by real alternating directory/program access.
