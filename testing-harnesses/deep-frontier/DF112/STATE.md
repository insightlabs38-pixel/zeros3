# DF112 state

DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED (DF112_READY 714821ad, candidate 88285fbf; integrated and
published with DF113, tested 871b634a: fast and authority PASS, testing-harnesses/deep-frontier/DF113/raw/qualification.txt).

- Owner token: released (was df112r-90ea398743ef; prior df112-c3728111f48b).
- Baseline: research/next aad58753eed8bee18da5e77d9fccb7a55d18a853 (DF110_COMPLETE DF111_COMPLETE DF110_DF111_INTEGRATED).
- Candidate: 88285fbf99234340245398b0c618ae182b0aebdc (research/df112). Commits after it change only DF112 state.
- Lease: released at DF112_READY.
- Receipts: focused DF112/rep/structured set, targeted race and lifecycle selection passed on ac723dad (prior owner);
  candidate differs from it only by one comment and lab/report files; TestDF112 passes on the candidate. No full
  gates on a contributor candidate (integration runs fast and authority once).
- Interface changes: README "Interface for DF113 and integration" (repDerivedOf, startRepStream size, rgReplaySST
  index 8, read-table key). No persistent format change.
- Generated: rgProducerSource and source/test maps regenerated at integration.
- Remaining work: none. Future research: IDEAS.md.
