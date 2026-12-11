# MA1322: plain-journal assembly scratch misses the speed gate

Tested retaining one 512 KiB-capped journal assembly buffer per
prune operation, separate from MA1317's JSON buffer. The ordinary
append follows the same write, sync, watermark, and cursor logic.
The prototype does not provide scratch to grouped/unit commits
and no store retains this scratch after prune returns.

All 24 cloned stores wrote identical full journal bytes and reopened
with identical rows and current object contents. At the production
256 KiB target (34,560 IDs, six frames), median total allocated bytes
fell 38.04 → 36.88 MB in 3/4 timing pairs. Median apply rose
42.79 → 49.54 ms, with just 1/4 timing pairs favoring scratch.
Live heap before the first frame was unchanged within 24 B; later
frames may retain the scratch and that was not measured here.
A single-frame 576-ID control had effectively equal allocations
and no timing gain. No engine patch or default selected.
