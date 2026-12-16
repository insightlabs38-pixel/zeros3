# DF117 state

DF117_COMPLETE DF118_COMPLETE DF117_DF118_INTEGRATED

- Owner token: released (was df117-cd8ae9bd4ed4; integrator). DF118 token df118-49cab96d2d72 released at DF118_READY.
- Baseline: research/next 36c8ab2585206a0de010aad79f6c867dce2be12e (DF115_DF116_INTEGRATED), agreed with DF118.
- Candidates: DF117_READY 350c875b (research/df117 cf95e8f3), DF118_READY 2ee8dba9 (research/df118 7279eb32).
- Tested SHA: 16585bc7d24c3b7b7654d96281f64042bf4ba50b (research/df117-118-integration). Lanes once each:
  validate.sh fast PASS; validate.sh authority (non-race): native lane 125 selected, 0 failing; authority lane 2605
  selected, 3 failing (TestDF117 test premises under retire-all, raw/qualification.txt). Test-only fix bedb5815;
  the invalidated coverage (TestDF117*) rerun strict in authority and normal modes: 7/7 pass each.
- Lease: released at closure (DF117 integrator, DF118 contributor).
- Published: research/next fast-forwarded (non-forced) to the closure commit.
- Remaining work: none. Results, negatives and limits: README; beyond scope: IDEAS.
