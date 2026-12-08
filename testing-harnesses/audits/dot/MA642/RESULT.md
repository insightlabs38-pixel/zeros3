# MA642: repeated snapshot scans dominate some high-residency offloads

Same verified native operation as MA640, scaled from 768 to 4,096 and 12,288 cache files. Every one of the 16 timed arms uploaded/read back exactly, retained exact object reads, and reported actual cache usage. Runs ended with the same sized cache; they are focused wall-clock attribution under a local signed endpoint, not WAN or end-to-end S3 promises.

| Tracked files | Actual physical tracked bytes | Reconciliation portion of total timed offload (both pins and shapes) |
|---:|---:|---:|
| 4,096 | 83,886,080 | 24.6–35.6% |
| 12,288 | 251,658,240 | 52.8–65.2% |

The largest case made 307,200 tracked-file observations across 25 snapshots. It would be a mistake to remove the underlying physical accounting, which covers actual files and changes cache state. It would also be a mistake to assume a new CLI process has this tracked in-memory population. MA643 tests both entry conditions, and MA644 is a private exactness and cancellation trial changing only when the report obtains its final disk-usage snapshot.
