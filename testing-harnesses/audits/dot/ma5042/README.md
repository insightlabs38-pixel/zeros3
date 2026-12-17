# MA5042: stack and exact-capacity ready-retire buffers

Exact MA5038 comparator and visit order across thirteen deterministic
full-digest ready/population shapes, ordinary and race. Five non-race
benchmark repeats per arm; timings are medians from isolated setup and
traversal, not filesystem-pass time. The same in-frame visitor consumes
each buffer. No production patch.

| Workload (entries/ready) | Heap B/op | Stack 8 / 16 B/op | Two-pass B/op |
|---|---:|---:|---:|
| 8 / 1 | 0 | 0 / 0 | 0 |
| 8 / 8 | 448 | 0 / 0 | 256 |
| 16 / 16 | 960 | 512 / 0 | 512 |
| 4096 / 8 | 448 | 0 / 0 | 256 |
| 4096 / 2048 | 193,088 | 192,640 / 192,128 | 65,536 |
| 4096 / 4096 | 422,464 | 422,016 / 421,504 | 131,072 |

Stack-eight cut cap-eight setup from 766 to 541 ns at full readiness,
but was essentially tied at one ready entry and lost on the 64/64 and
4096/4096 medians. Stack-16 was slower on 4096/8 (53.8 vs 45.4 us).
Two-pass helped dense allocation and 4096/4096 elapsed (1.195 vs 1.325
ms), but more than doubled 4096/8 setup (92.4 vs 45.4 us). No broad
winner. Keep MA5038's already qualified ready-only path. A bounded
small-backlog route may be worth a separate native holdout if real
ready-queue incidence justifies it; never use capacity alone to select
the two-pass path.
