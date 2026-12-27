# DF221 state

- Status: **DF221_READY**. Contributor slot 2 of group DF220-DF223; DF223 integrates, qualifies and publishes. Report: README.md.
- Owner token: df221-298df6117882. Lease RELEASED 2026-12-27T05:17:19Z; renewal stopped.
- Baseline pin: research/next eaaea2a8b29182db693a14507e014b138e35c0a3 (DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE
  DF216_DF217_DF218_DF219_INTEGRATED, all leases released; 44 commits FF from 3d9d7c5f, identity clean). Tested source f096e86d57896c4b8500f7245541d24ef4c9fa34,
  engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe. Gates there (DF219 raw/gate.txt): authority clean 1410 s; fast FAILED 1 of 3228 (TestDF159Groups,
  unchanged protection code, not fixed). Not a clean fast gate.
- Predecessor slot DF217: COMPLETE, READY 6e31ed20 and released, published at the pin. No recovery was needed.
- Candidate: commit ba91fd072f132dcb42434a190bad3de727b8523b; zeros3.go 7a7b7b56b2fd710f43d9e4ed6c87ce5ce02bfb1d, zeros3_df221_test.go 0cc8fb9a11a63cd1d13b1eb1bb8543e478f30034,
  zeros3_df221_lab_test.go 75fc448d04f9434f85d4819cff133e15e8b84ece (build tag df221lab). The commit after it holds only this file.
- Rounds (raw/rounds.jsonl, held-out cmark included) ran on engine 475529e58efeb0edd0675893ed7ff450ba335810 (commit bb917c2c); the candidate differs only in not skipping
  the put of a blob described before (TestDF221AfterTrim). raw/confirm.jsonl, life3, storms and oracle ran on the candidate's engine. Focused tests: raw/tests.txt.
- Also changed: srcmap.py (one row), docs OPERATIONS, ARCHITECTURE, ZEROS3_PROTOCOL, STATUS. Development file zeros3_actions.go of the active checkpoints is gone; its content is section 16zf2.
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Not regenerated: source map, producer sums (TestDF45ProducerIdentity
  fails until then), test costs (timings in raw/tests.txt).
- Held-out expectations missed, reported: warm 1.26 (bound 1.25), cold 1.23 (1.2), store as left 1.23 times bazel-remote's (1.15).
- Interfaces and allocations: README.md, "For DF223". Remaining obligations: none.
