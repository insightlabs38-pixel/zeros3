# MA4776 complete: decompose signed DeleteObjects allocations

Exact DF123/124 derivative. Four signed mixed 1,000-key requests,
with missing keys and one unsupported version per eight rows:

| Ordinary, noisy replies | Allocated bytes | Allocations | Median time |
|---|---:|---:|---:|
| Stock / stock repeat | 4.46 / 4.46 MB | 23,564 / 23,568 | 2.48 / 2.40 ms |
| One completion channel | 4.07 MB | 20,064 | 2.03 ms |
| Contiguous mutation storage | 4.43 MB | 20,068 | 2.38 ms |
| XML sizing only | 3.59 MB | 23,496 | 2.12 ms |
| Combined | 3.16 MB | 16,504 | 1.76 ms |

Combined beat both ordinary noisy controls 6/6 and quiet
5/6. Under race, noisy allocation fell 5.24→3.94 MB and quiet
3.93→3.24 MB; elapsed was not consistently better. All signed
headers/XML remained exact. This is dispatch/queue/reply cost
on missing-key traffic, not a live-delete or fsync speed claim.

The stock signed DeleteObjects suites separately passed three
normal and three race groups on combined mode, including
existing objects, version refusals and history/prune/GC. The
first race binary copy ran out of disk before tests; exact
normal receipt was reused, and only the missing race build and
new durable lanes ran. [MA4786](../ma4786/PLAN.md) is a separate
clean stamp with concurrent signed deletes/reopen and group-cut
coverage.
