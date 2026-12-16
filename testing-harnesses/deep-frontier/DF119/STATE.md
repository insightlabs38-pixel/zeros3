# DF119 state

Recovery claim (odd integrator; partner DF120 peer repair / independent-domain protection).

- Owner token: df119-85f89e933910 (recovery of df119-8b19aa26f77c, whose lease expired 2026-12-16T22:48:55Z unrenewed; its
  routine stopped at a usage limit at 22:08Z). Lease expires 2026-12-16T23:59:28Z (UTC), renewed by STATE commits.
- Baseline: research/next ad28b485ba392d39b0d001ebfde469ff54dc1ed3 (DF117_DF118_INTEGRATED), same as DF120 claim.
- Latest verified checkpoint: DF119_READY fb7d6e12 (candidate ada6e24d); TestDF119* pass on this host.
- Remaining: (1) B remote-proof fault test on the restore-via-copy path (clock skew, multipart ETag, replacement
  with old metadata, missing, same-size change, refused LIST, released) and the sampling / rolling-refresh study,
  both absent from the candidate; re-freeze DF119_READY. (2) Integration: wait DF120_READY + released contributor
  lease; merge on research/df119-120-integration; regenerate Source map (DF106 tocshift.py against ad28b485) and
  rgProducerSource from combined source; interaction test: peer repair of a store restored from a linked artifact
  (protected closure, artifacts untouched); validate.sh fast and authority (non-race) once each; publish
  DF119_COMPLETE DF120_COMPLETE DF119_DF120_INTEGRATED.
