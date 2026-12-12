# DF81 similarity audit handoff
Baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Everything here is an audit
artifact on audit/dot, not adoption on another branch.

- [MA2249](ma2249/README.md): standalone patch for equivalent 16-byte sketch
  windows over contiguous bytes, preserving read geometry, the buffer pool,
  fingerprints, persisted identities and format. Native focused/race/amd64/
  arm64 qualification. All 60 real file-backed receipts and 140 boundary/
  short-read comparisons exact.
- [MA2251](ma2251/README.md): reject fusing the two rolling hash scans,
  14–22% more native extractor CPU across the three archive families;
  exact outputs and a separate positive control of adaptive density level.
- [MA2253](ma2253/README.md) first measured whole-index builds. Exact
  artifacts and restores, but raw wall was mixed and the subsequent source phase varied.
  [MA2258](ma2258/README.md) added two actually identical stock controls,
  stable read counts, and separate source/verification time. The remaining
  phase fell 32–37% across tested curl/nginx pairs, without requiring a
  universal claim about full build latency.
- [MA2254](ma2254/README.md) is a separate in-memory single-part experiment
  on 432 real archive files, exact and 27–39% lower CPU across lanes.
  It doesn't explain streaming build timings; the two changes affect
  different call sites. [MA2259](ma2259/README.md) qualifies a standalone patch with the original multi-part path.

Use [pinned public fixtures](df81-release-fixtures.sha256) and
`bash df81-release-fixtures.sh NEW_DIRECTORY` to build the same corpus.
Historical [LR301](LR301/RESULT.md) and recent [LR701](lr701/README.md) explain
why neither new CDC boundaries nor similarity scoring was needed.
