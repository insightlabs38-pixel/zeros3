# DF43 method

1. **Phase A, attribution** (`raw/phaseA`, DF42 engine). `TestDF39IntegratedProfile` (the DF39 integrated
   workload: versioned text/random families, serving optimizer, online maintenance, cold reopen + deep verify) with
   CPU and allocation profiles. A lab test (`code/zeros3_df43lab_test.go`, copied into the root only for a run)
   wrote an inuse heap profile at each new post-GC live-heap maximum (owners of the peak), and a 20 ms timeline of
   VmRSS, live heap and heap goal. A temporary trace of `authIdxCache.get` (caller line, base, table bytes, build
   time) gave reuse distances; LRU and Belady replacement were simulated on it. `TestDF43MaintScale` measured online
   maintenance passes at 1k-60k objects: first pass, no-op passes, and 0.1/1/10% changed passes.
2. **Screening** (`raw/dev`, dev seeds 1 and 2 only). Constant-only variants (source and index cache budgets)
   separated memory from mechanism. Each mechanism variant was required to keep the outcome digest (every
   record's form, bases and pieces) byte-identical. `code/run1.py` records child user+sys CPU and ru_maxrss from
   wait4. Lanes: GOMAXPROCS=1 and GOMEMLIMIT=400MiB.
3. **Correctness.** Differential tests against the target-by-target control and the DF38 sort-and-compact union
   (`zeros3_df43_test.go`), malformed/late root refusal, decoder agreement on every prefix, recycled-table
   identity, admission bound. Existing DF28/DF38/DF39 tests cover warm verification, collect fail-closed
   behaviour and index identity.
4. **Frozen confirmation** (`FROZEN.md`, committed `5bdec2d4` before the first holdout run). `code/h43.sh`:
   fresh seeds, incumbent `cc44a306` vs candidate `a47959a2`, interleaved, 3 repetitions, nothing else running.
   `code/h43_rules.py` applies R1-R8 once.
5. **Qualification.** Q1 runner as amended (fast, root-qualify strict, authority both lanes with the G1 ledger),
   targeted t1run race on the changed subsystems, fuzz of the root-manifest parser, static checks.
