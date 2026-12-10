# DF65 state

- Owner token: 12ab82e3a5bd10a479e9c859c2b579ec
- Baseline: research/next 3089901d (DF64 close: DF64_COMPLETE); engine zeros3.go 72712a95…
- Lease until: 2026-12-10T09:20Z (UTC)
- Status: DF65_READY. Candidate: research/df65 at the commit carrying this line (code as of e8b8ef33; engine zeros3.go a8df57d9…)
- Changes: direct-pack tail route (a provably loose tail skips the staging pack), verified-layout publish (no post-rename re-read, feature scans in one pass), lazy packWriter buffers, right-sized builder entries. No format, wire, policy or verification-contract change. Source map and rgProducerSource regenerated; producer sums unchanged.
- Results (raw/ab3-summary.txt, A/E/A2): 70 MiB PUT wall −13%, CPU −6%, writes 1.086 → 1.001 B/B; 66/134 MiB −3/−4% wall; held heap per novel 2–8 MiB PUT −58%; publish and DF60Store lanes within the A/A band.
- Qualification: focused (raw/qual-focused.txt: direct-pack, direct-pack-life, P1A/P1B, FB03 CAS, FB10, layout, repack/P3/compact, pack writer/CAS batch/B4, plus 316 C17/DF50–64/DF52/rep/authority-crash tests) PASS; targeted -race over 70 tests PASS, no race (raw/qual-race.txt); static PASS (raw/static.txt).
- Q60-1: pre-existing, open. Candidate 5/8 vs base 6/8 faulting at GOGC=5 (raw/q60-candidate.txt); evidence in README and IDEAS D65-Q.
- Limits/risks: the tail route depends on the declared size (`ingestOptions.size`); unknown-size streams keep the old path. A repeat PUT whose tail is all duplicates allocates one empty CAS batch. Not run: full root/authority lanes (per protocol).
- Remaining: wait for DF66_READY, then DF65/DF66 integration (research/df65-66-integration) and publication to research/next
