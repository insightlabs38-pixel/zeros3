# DF65 state

- Owner token: 12ab82e3a5bd10a479e9c859c2b579ec
- Baseline: research/next 3089901d (DF64 close: DF64_COMPLETE); engine zeros3.go 72712a95…
- Lease: released
- Status: closed, DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED
- Candidates: DF65_READY 3b01e784 (code e8b8ef33, engine a8df57d9…); DF66_READY ba3a7b49 (code 329939f5, engine 82a2b00a…; DF66 recovered by this owner, no DF66 session was scheduled)
- Integrated: research/df65-66-integration merges of both READY SHAs on 3089901d; combined engine zeros3.go 971ed414…. Conflicts only in generated content (source map, rgProducerSource), regenerated; producer sums unchanged; combined code = DF65 delta ∪ DF66 delta (checked line-for-line).
- Combined panel vs 3089901d (raw/integration/panel-summary.txt, A/I/A2): 70 MiB PUT wall −5/−12%, CPU −3/−5%; LIST/1000 allocations −45%; held heap per novel 2–8 MiB PUT −58%; publish, DF60Store and 4 KiB PUT within A/A.
- Qualification (integrated engine): scripts/validate.sh fast PASS (2079 tests: 1821 pass, 258 policy skip, 0 failing); impacted joint regression 930 test runs PASS (raw/integration/qual-joint.txt); targeted -race 50 tests PASS, no race; static PASS (gofmt, vet, standalone linux/amd64+arm64, no requirements, source/test maps, producer identity). Not run (per protocol): strict root, authority, authority-race lanes.
- Prior debt, unresolved: Q60-1 heap fault (base 5/6, integrated 3/6 faulting at GOGC=5; IDEAS D65-Q); TestB4InFlightPutAcrossPass and TestFB03_ConcurrentSinksLinearizable flakes not reopened (unchanged paths; their focused groups passed).
- Next: DF67/DF68 may pin the research/next commit carrying DF65_DF66_INTEGRATED. Handoffs in DF65/IDEAS.md and DF66/IDEAS.md.
