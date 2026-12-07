# LR254: complete-archive lifetime placement is unproductive
**Verdict: no patch.** Exact independent native frames for 892 chunk occurrences, eight pinned release tars, 106,905,600 plaintext bytes. [Acquisition/pins](PLAN.md), [native verification](TRACE.md), [model](lifetime_placement.py).

* Both online carry placements matched baseline on total writes, rewrites, staging peak and root-pack visits in all 54 matched cells.
* A future-informed two-bucket split changed writes in 18/54 cells, median gain zero. In the best relative cell, serial/keep1/8MiB/75%, total writes fell from 20,281,357 B to 20,274,326 B (0.035%; rewrite-only down 2.38%). Peak unchanged and root-pack visits rose from 28 to 29. This split is diagnostic, not an optimal bound.
* New input pack order and price held fixed. This is a simulated single-copy collector with native record bytes, not measured SSD amplification, advanced native delta/archive behavior, or production compaction.
* The late-stage-result is not surprising given only 3.11–4.30% exact encoded-payload overlap in consecutive curl archives. [LR255](../LR255/RESULT.md) separates file identity from tar ordering.

`python3 lifetime_placement.py records.jsonl > lifecycle.jsonl` regenerates the grid. [Full compact grid](raw/grid.tsv) and [receipt hashes](raw/receipts.sha256) are retained.
