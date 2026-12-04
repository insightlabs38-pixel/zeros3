# F17 patches

Base: **89cf2f4aa700d6db8748e8fdde39de115e260e43** (DF29 close). Each patch is a unified diff of `zeros3.go` or one
test file, checked with `git apply --check` on a pristine detached worktree of that SHA, individually and the two
engine patches together. Research instruments, not integration candidates: none is applied anywhere but in
detached scratch worktrees, and none is claimed to apply to research/next or DF30.

| patch | scope | default behaviour | evidence | missing production gates |
|---|---|---|---|---|
| `F17-X-multidict-cold-research.patch` (zeros3.go, +113/-2) | `tier rebalance` may take an offline plan: `ZEROS3_F17_COLDPLAN` (TSV chunk SHA -> dictionary SHA or `-`) and `ZEROS3_F17_COLDDICTS` (directory of dictionaries). Each planned dictionary is staged like the engine's own (stream and "ZSND" copy); each record is coded with its planned one; staging is serial while a plan is active; prints `F17COLDPLAN batch=.. planned=.. with_dict=.. dicts=..` on stderr. | Unchanged when the variables are unset (the plan loader returns nil; staging takes the existing path). | raw/cold-md.jsonl via code/run_cold_md.sh and code/run_cold_all.sh; unmodified 89cf2f4 `verify -deep` on every lane (F17-001) | An in-engine planner (no offline plan or Python); parallel staging; crash, cancel and restart tests of a half-staged multi-dictionary batch; gc/repack keeping a dictionary record alive while any record names it; remote cold read cost; `packDicts` cache sizing (64 entries) |
| `F17-research-pinfree.patch` (zeros3.go) | `OptimizePolicy` gains `baseFilter` and `pinFreeStart`; for a partition holding a non-live node, an extra arborescence start that may not base on non-live nodes (their roots priced 0), a depth-feasible re-hang and MaxEvals/4 local search, kept only if the objective is lower. Switch: policy field or `ZEROS3_F17_PINFREE=1`. Plan cache off when `baseFilter` is set; the plan-cache key gains `pinFreeStart`. | Start off: plans identical to the base engine. The changed plan-cache key means plan-cache entries written by the base engine are not reused (a one-time miss, not a correctness change). | Targeted optimizer suites (B6, B7, B10 splice, eight authority lifecycle/planner tests) PASS with the start off and on (code/run_pat_tests.sh); ROOTSUITE. F17-003, F17-004 | Explain the vue rolling regression; recheck on DF30's objective; decide whether the exact oracle (F17-I004) replaces it |
| `F17-df27-family-subset.patch` (zeros3_df27_linux_test.go) | `ZEROS3_DF27_ONLY=a,b` restricts TestDF27Lifecycle to named families (the GNU families were unreachable from this host). | Unchanged when unset. | raw/df27-caniuse.jsonl (F17-008) | None (test-only instrument) |

Commands: REPRODUCE.md sections 1, 3 and 6.
