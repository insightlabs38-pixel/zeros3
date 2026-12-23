# DF140 state

- Status: **DF140_READY**. Contributor slot 1 of group DF140/DF141/DF142/DF143. DF143 integrates, qualifies and publishes.
- Owner token: df140-39c3c3c93efa. Lease claimed 2026-12-23T01:31:06Z, **RELEASED** 2026-12-23T02:54Z.
- Baseline pin: research/next 8c8941471b643db3f833a6246fb3f0795041c396 (DF136 to DF139 complete and integrated, all leases released),
  engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Predecessor slot DF136 is READY (223e6d3e) and in the pin; no recovery was needed.
- Candidate: zeros3.go blob d00ac00799d3eb6be07d24aa47177b326d50dda3, zeros3_df140_test.go blob 204348e34de0ae5802b48502c07664c77603e127.
- Evidence: raw/tests.txt (focused set, normal and retire-all, race, fuzz), raw/hold.md, raw/scale.txt. validate.sh fast and authority were not run.
- Assignment open: nothing. The unavailable contracts are under "Limits" in README.md.

For DF143, beyond the README's section: regenerate with `python3 testing-harnesses/z4/c1/srcmap.py zeros3.go`, then
`ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$' .`. Focused check: `code/focused.sh TEST_BINARY OUT [normal|retire]`; set
`DF140_OLD_ENGINE` to a binary of the pin to include the fencing case.
