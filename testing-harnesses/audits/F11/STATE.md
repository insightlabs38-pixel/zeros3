# F11 — Testing architecture, qualification integrity and development efficiency · STATE

- State: **active** (claimed 2026-12-03T07:12:41Z)
- Run token: `f209d3130ecc67e36ac4bb58de656660`
- Lease-until: 2026-12-03T08:08:20Z
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close, set by the branch creator)
- Audited source (primary): `e8e86c5` (DF27 close on research/next; engine zeros3.go identical to DF27 qualified `fcc250c`, tests include the post-qualification fix `224a317`)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F11_TESTING_QUALIFICATION.md in full; verified DF26 terminal close (6e24966) is an ancestor of origin/research/next and DF27 closed at e8e86c5.

- Test inventory at e8e86c5: `go test -c` cold 42 s wall / 105 CPU-s; 2104 listed (2049 Test + 55 Fuzz, 52 Benchmark, 0 Example) = DF27 receipt count (raw/test_list_e8e86c5.txt).
- 72 Test + 1 Fuzz sit behind 13 build tags and never run in the root suite or any script; `go vet -tags` per lane (raw/tag_lanes_vet.txt): b8bench no longer compiles since DF22 ed5629a (`cmpOr` redeclared), df15framing needs its DF15 patch by design, the other 11 lanes type-check.
- Historical test edits DF21..DF27 screened with code/funcdiff (AST diff of every root *_test.go function, raw/testdiff/DF2x.tsv): modified tests per batch DF21 6, DF22 0, DF23 1, DF24 0 (2 helpers), DF25 9 (8 tag-gated bench lanes + TestDF16DefaultEnvelopeUnchanged), DF26 1, DF27 0 (plus the in-batch post-qualification fix 224a317). All diffs read by hand.
- Global-state screen (code/seams, raw/seams.tsv): no t.Parallel anywhere in the root suite; 795 assignments to package-level variables from tests, 203 t.Setenv; in-process parallelism is unsafe, process-level partitioning is the safe axis.
- Full root suite running once through the repository's own runner (testing-harnesses/harness/t1run, -fresh -update-costs, 4 jobs) for per-test wall/CPU/RSS/disk.

## Next
- Inventory suite, CI and receipts at e8e86c5; build once and collect per-test timing; historical assertion review (part B).

## Decisions (owner away; recorded here)
- Owner runs the campaign as separate tasks; this run does F11 only, alongside an F12 task that may share compute. F7-F10 are closed and read as evidence only.
