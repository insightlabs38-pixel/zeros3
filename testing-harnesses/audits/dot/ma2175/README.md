# MA2175: Clone-matched whole-summary reuse holdout

Hold out source inputs across curl, nginx, and zstd and begin every timed plan from a fresh copy of the same persisted cache state for its lane. Eight-, 96-, and 192-piece pins exercise different keeper widths. Full report projection, all selected transitions and physical/model costs match in 84 real dry plans. There is one equivalent current/local summary reuse per candidate run; the changed global report still executes normally.

| Matched warm cache | Allocation | Paired CPU | Paired wall |
| --- | ---: | ---: | ---: |
| Curl, 8 pieces | 0.990× | 1.010× | 1.015× |
| Nginx, 96 pieces | 0.945× | 0.940× | 0.943× |
| Zstd, 192 pieces | 0.911× | 0.956× | 0.954× |

Ratios are paired medians from seven runs per lane. Allocation wins all seven in both wide warm lanes; wall wins five and six of seven. In cold plans allocation is 1.017–1.025× and wall mixed, so don't generalize warm gains. Use the MA2172 generator with this test. Selected implementation should keep only the equivalent current/local fast path and leave global reporting untouched.
