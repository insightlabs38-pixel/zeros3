# MA2874 — Borrowing run metadata beats copying on native cohorts

Compared stock, reserve-only, reserve plus copied streaming, and
reserve plus synchronous buffered borrow. The borrowed bytes are
used for checksum and endian decoding before the next reader
operation. Original fingerprints, bucket ends, descriptors, and
row/distinct counts matched exactly on all five real run files.

| Native run cohort | Arm | CPU vs stock | Allocation vs stock |
|---|---|---:|---:|
| Default million-row | Reserve | 0.840× | 0.853× |
| Default million-row | Copied stream + reserve | 0.912× | 0.589× |
| Default million-row | Borrow + reserve | 0.815× | 0.578× |
| Small native | Borrow + reserve | 0.959× | 0.921× |

Large borrow improved CPU in all seven pairs; small borrow in five.
This is run metadata opening rather than total restart.
[MA2876](../ma2876/PLAN.md) charges full reopen and validates signed
reads before a clean patch decision.
