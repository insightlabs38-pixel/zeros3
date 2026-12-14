# MA3168 — test whether two existing GETs can safely gate scrub grouping

MA3165's two-worker 25 ms replay was 28% faster, but its zero-delay
two-worker replay was 24% slower. Investigate a conservative candidate:
verify two already-required remote packs first, then allow the tested
4 MiB groups only if those fresh response-header timings indicate
at least 15 ms. No new probe requests; no persistent state or proposed
CLI flag. The test resets only its owned link estimator between paired
arms, not a production cache.

Reserve unseen stable inter-request delay cases (2, 12 and 40 ms)
plus two shifts after the first two actual GETs (fast→slow and
slow→fast). Keep two slots, signed reads, exact pack/member verification,
origin byte accounting, and one buffer per worker. Compare actual scrub
with five interleaved candidate/same-path pairs. This loopback
experiment will not establish WAN generality; reject universal
adoption if low conditions, pilot barrier or a link shift regresses
beyond same-path noise.

Use the existing link timing estimator from two verified reads without
an extra signed probe. The test pins the incumbent adaptive span setting
off for both arms to isolate grouping from adaptive request sizing.
