# MA3262: Multipart scan compaction transfers to DF97/98

Repeat the one-run differential on the exact DF97/98 owner,
using stock multipart digest decoding in both arms. The only
candidate change is one ordered multipart run in place of the
per-session manifest-shaped steps and duplicate pointer slice.

| Synthetic roster | Stock → one-run allocated bytes |
| --- | ---: |
| 1,024, mixed | 888,050 → 410,459 |
| 16,384, mixed | 16,968,406 → 5,475,875 |
| 65,536, mixed | 70,962,552 → 21,655,112 |
| 65,536, extra sessions empty | 61,445,220 → 12,139,642 |

Three method repetitions and a duplicate stock control. In the
largest mixed case the candidate cut allocations 69%, with
median elapsed 66.64 / 42.37 / 63.51 ms across stock, candidate
and duplicate stock. Not a claim about retained heap, HTTP or
filesystem latency.

Current/history/snapshot roots and the full ordered observer
trace are exact across analyzer blocks. Only the already unordered
manifest digest table is canonicalized. Normal and race both passed. Explicit zero/one-session
fallback and actual loose shared expiry/reopen also pass. The
[clean port](../ma3268/PLAN.md) changes no format or retention rule;
its exact producer stamp and compatibility checks are separate.
