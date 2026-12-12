# MA2392: check the integrated DF84/85 follow-ons together

This is an interaction check on the frozen DF84/85 checkout, not a recommendation to merge everything. Start with MA2377 and compose, in order, exact-generation local descriptors (MA2380), pipelined remote client-edge handling (MA2384), bounded verified bundle prefetch (MA2385), mark-bound quiet pricing (MA2390), and compact small-pack ordering (MA2391). Each standalone stage must have a zero exit receipt. All generators composed successfully in a disposable preflight (pre-gofmt blob `4f8b9ecf76834e6bfaadcf706d961eb347c1bd31`). Native qualification restamps identity once, reapplies the exact final patch and checks named focus/race cases plus Linux amd64/arm64 builds. No additive speedup or GET reduction is implied. MA2393–MA2396 remain separate experiments.

## Native interaction result

Producer-stamped engine `87590d5b1ea87756e37aac913eddb751c5aba2f5` on integrated DF84/85 `1e8387833974f850320e4300b07b1a7cdcfc0d91`. Exact patch reapplication and eleven focused checks passed. All six combined targeted race checks passed, including the drained prefetch pressure test, cancellation, descriptor leasing, signed multi-member byte equality and the two maintenance paths. Both CGO-free Linux builds passed (amd64 and arm64; no ARM execution). The merged candidate's signed reads are reproducibility checks, not an independent A/B or an additive GET result.

The full focused and race logs are stored as gzip plus Base64. Decode with `base64 -d raw/focus.log.gz.b64 | gzip -dc >raw/focus.log` (likewise for race) and check `raw/log-checks.sha256` from the raw directory. `raw/passed.txt` is the compact success index. No full root suite was run.
