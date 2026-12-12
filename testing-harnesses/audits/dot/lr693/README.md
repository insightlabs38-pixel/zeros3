# LR693: Scope partial planner reuse by selected dependencies

[Incr (OSDI '26)](https://www.usenix.org/system/files/osdi26-xie-yizheng.pdf) tracks effects and dependencies to avoid re-executing unchanged work. [DBSP (VLDB Journal 2025)](https://mihaibudiu.github.io/work/budiu-vldb25.pdf) formalizes maintaining derived outputs when inputs change. In ZeroS3, reuse would be **within one optimizer graph**, for pure modeled read-probe contributions only. It must not skip any search, change stored cache keys, or replace backend reads. Checking a root's option alone is insufficient in general because another node in its selected base closure can change.

Count exact selected-closure equality per live root in the actual current, local and global evaluation vectors. Two release-source groups contain similar histories and isolated incompressible controls, for ten live roots per plan. Twelve full dry runs agree on these counts, including cache-on and cache-off:

| Pair | Identical roots by option | Identical full selected closures |
| --- | ---: | ---: |
| CDC → current | 2/10 | 2/10 |
| Current → local | 10/10 | 10/10 |
| Local → chosen global | 7/10 | 7/10 |
| CDC → chosen global | 3/10 | 3/10 |

These are eligibility counts, not measured cache hits or speedups. This fixture gives no instance where matching the root alone would change the count; production logic must still compare the bases. Whole-summary reuse should handle the equal current/local case first. Only pursue per-root probe reuse on remaining changed plans if the incremental gain survives full execution.
