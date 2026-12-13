# Native packed-read candidate selection

Read-only owner engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Audit artifacts only on `audit/dot`; no format or checksum change.

- [MA2783](ma2783/README.md) yields hot copies before examining
  all lower tiers. Actual packed-read CPU fell 14–27% with
  30–100% hits; miss controls were about 5–6% higher.
  Exact order checks, ordinary payload reads and both
  large and source-derived archive cohorts passed.
- Existing windowed serving reads only use the first hot
  location. Test direct primary selection independently,
  with signed exact reads plus live and retired tier controls.
- No default or format change has been selected.
- [MA2784](ma2784/README.md) matched 6,144 signed native whole
  and range responses. Default lazy reduced locator visits
  27,145→13,911 and opt-in direct primary 27,145→665; payload
  checks and successful windows unchanged. Whole-handler gains
  were small and mixed, so no general S3 speedup claim.

## Exact-owner point and existing-cache controls

- MA2785: large point reads with 30% or 100% hits used 11–13% less
  CPU (5/6 pairs each). Exact owner vs candidate, cold-only, one-level
  and miss-only controls; the real archive hit gains did not reproduce.
  Not a general S3 or default recommendation.
- LR817 and MA2787: the existing default body cache removed 85% of
  native routing visits across 576 signed requests after a cold start;
  96% by phase six. No separate location cache selected for this lane.
- [MA2786](ma2786/README.md): independent opt-in window selector
  patch sealed, with 4,608 exact native signed comparisons, tier
  controls, race detector, and both Linux builds. No default change.
- [MA2789](ma2789/README.md) seals an independent generic lazy-read
  patch while leaving the eager collector intact. Exact cold/large
  payloads, fallback/tier controls, races and two Linux builds passed.
- [MA2788](ma2788/README.md) ruled out the broader pointer-return
  shortcut on tested wide reads. [LR818](lr818/README.md) separates
  real locator geometry from modeled read-window sizing.
- [MA2800](ma2800/README.md): standalone small-piece prefetch
  patch guarded by remote registration, exact signed and race
  checks, native remote smoke, and both Linux builds.
