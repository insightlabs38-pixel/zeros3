# MA1795: bounded ranking rather than sorting all repack candidates

When `MaxSourcePacks` limits an existing eligible list, native repack stable-sorts every candidate by expected benefit although it retains only a small prefix. This exact experiment keeps a heap of scores and original ordinals, retaining an earlier pack on a boundary tie. It then orders only the winners. No eligibility, scoring, liveness, survivor order, or default setting change.

| Candidate count and cap | Old in-place stable ranking | Bounded heap | Extra bytes allocated |
|---|---:|---:|---:|
| 512 / 8 | 199.7 µs | 3.0 µs | 1,560 |
| 8,192 / 16 | 5.88 ms | 56.8 µs | 3,352 |
| 32,768 / 32 | 29.46 ms | 234.8 µs | 6,680 |
| 32,768 / 4,096 | 30.49 ms | 2.85 ms | 753,688 |

Selector-only medians in five rotated pairs, with fixture copying excluded from timing. Ordered structures and all ties match stable sort in 90 tests, including all-equal and partially tied cases. The 4,096-cap lane is evidence for an algorithm trade, not a proposed memory use; the clean candidate limits this path to 256 winners. It does not make pack inventory or replacement I/O faster.

Reproduce: apply this directory's generator to disposable pinned DF79 source, gofmt and add the root test, then `go test -short -v -count=1 -run '^TestMA1795'`.
