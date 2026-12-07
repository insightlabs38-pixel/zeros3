# MA309: A restart does not tell which cached generation is still hot

**Neither policy selected.** Compare the existing registered-first reclaim
with untracked-first and untracked-first only above half the cache budget.
Two budgets × six workloads × three real cache policies. Each verified hit
was compared with the generated original 16 KiB page. No remote cloud used;
the miss path performs the normal local cache fill.

| 32 MiB workload | Incumbent misses | Untracked first | Half-budget old floor |
|---|---:|---:|---:|
| Same working set | 0 | 0 | 0 |
| Disjoint recurrent | 5,720 | 1,430 | 5,720 |
| Half overlap, recurrent | 5,005 | 715 | 5,005 |
| One new scan, then old returns | 1,430 | 2,860 | 2,041 |
| Skewed growth | 832 | 618 | 618 |
| Skewed growth, then old return | 397 | 441 | 441 |

The 8 MiB disjoint result similarly moved 1,520→380 only with unconditional
untracked-first. In the returning scan case that policy raised misses from
392→760; the floor still cost 556 misses. A fixed fractional floor did not
reliably solve either problem. Durable cache identity and accounting are
unchanged; policies are opt-in harness arms only.

A one-off scan and a permanently shifted working set can have the same
early request sequence. Next experiment: use bounded second-miss evidence
before evicting inherited data proactively. Slot CRC, reader integrity and
the current write budget remain untouched. Measure recovery lag and reject
the candidate if it buys shift wins by losing the scan-return holdout.
