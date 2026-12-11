# MA1685 | Qualified DF77/78 dry-GC path retention port

Base `6f3505b4ce112793e6ea6245bd2485b0f8933416`; engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Port the historical MA1631 idea only: do not retain deletion-path lists in a dry run. Keep the complete sorted directory walk, each metadata read, exact live-set proof and reported reclaim. Apply has the same deletion lists and order.

Eight focused tests, seven race tests, both Linux builds. Owned scratch roots had identical dry reports and exact signed survivor ranges before and after apply; packed, snapshot and multipart controls passed. Producer checksum table unchanged and zero-fuzz patch reconstruction exact. [MA1683](../MA1683/RESULT.md) measured about 4–5% less allocated bytes in current native dry runs. The distinct metadata-walker experiment is not included.
