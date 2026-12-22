# DF133 state

- Status: DF133_READY. Contributor slot 2 of group DF132/DF133/DF134/DF135. The integrator DF135 merges, qualifies and publishes.
- Owner token df133-82b24b1d924e: lease released 2026-12-22T15:11:50Z, renewal stopped. This branch stays as it is for DF135.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1, engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery was needed.
- Candidate engine blob (zeros3.go): e122075158403a3ad2dc04bf1f0c6cd0eb1a125f. Held-out results are from this code; the first control run is from
  f6ec1086, before the one post-freeze fix (README.md).
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF135: source map and producer sums on the combined tree, pack codec 8 (claimed by DF132 and DF135), then the gates.
- Nothing pending here. Limits and interfaces are in README.md, further work in IDEAS.md.
