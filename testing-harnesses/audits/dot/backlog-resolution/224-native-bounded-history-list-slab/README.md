# Bounded read-only history listing allocation
**Accepted independent native patch**, owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact replay of selected patch engine 6af8f605cb6a6209c7d513da1f9f19d5aa6a3e33.

Native persisted ListVersions decodes an owned pointer slice and allocates each history row separately. The broad reference used an ordinary bounded contiguous slab for 8–256 rows in ListVersions and captured graph lookups. No changes to decode grammar, fields, ordering, payload ownership, or mutable history first-touch. Actual native 8-key stores, depth1/8/32/128/256/512, create real histories, consolidate and reopen, 2048 calls per lane, four repetitions each in two rotated stock/broad panels. Lower depth timing was mixed, despite lower allocation count; 128/256 reproduced the stronger improvement.

| depth | operation | stock median ms | broad median ms | allocated objects stock → broad |
|---|---|---:|---:|---:|
| 128 | ListVersions | 115.39 | 89.36 | 1,065,131 → 805,046 |
| 256 | ListVersions | 186.49 | 164.11 | 2,113,866 → 1,591,577 |
| 128 | capture | 91.47 | 77.36 | 1,054,889 → 794,809 |
| 256 | capture | 175.81 | 158.12 | 2,103,599 → 1,581,338 |

Selected **only** native read-only ListVersions 128–256 archive rows; capture and mutable paths stay original (separate raw-root visitor study targets capture instead). A list owns this bounded slab; no persistent overlay retains it. Larger lists and smaller common lists keep independent allocation. This bounds the maximum retained array even if a caller holds a single row. Final selected panel identical archived row fields, order, native mutable first touch/prune, old capture invariance, reopened current body and deep verification for every depth. The candidate's 128/256 allocations are 804,984 / 1,591,496 in 2048 calls, versus stock 1,065,107 / 2,113,867; allocated byte totals essentially unchanged. Final narrow elapsed 103/202 ms, prior stock panels 100–116/177–208 ms and host variation clear; 8/32 stock-equivalent narrow controls ran slower in this panel despite identical object counts. Claim 24–25% fewer allocated objects on the selected path, not universal latency improvement or reduced retained bytes.

Independent compiled DF45 identity and exact patch replay pass. Broad and final selected concurrent writer/captured-reader/listing race checks passed; final concurrent fixture exercises depth128. Root history mutations, existing exact complete validation and per-row pointer ownership for mutable state unchanged. No cumulative work and no full gate.

Reproduce selected native.patch against exact owner; use zeros3_backlog_seal199_test.go and zeros3_backlog_hist224_narrow_test.go (the broad experiment uses zeros3_backlog_hist224_test.go instead; do not compile both copies together). Go1.27 GOMAXPROCS=2. `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_hist224_narrow_test.go -run '^TestBacklogHist224' -v`. Raw broad/stock/confirm/final/race/identity receipts retained; broad-reference.patch is unaccepted as written.
