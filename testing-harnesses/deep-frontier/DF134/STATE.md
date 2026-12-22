# DF134 state

- Status: DF134_READY. Contributor slot 3 of group DF132/DF133/DF134/DF135. The integrator DF135 merges, qualifies and publishes.
- Owner token df134-35c021e0902e: lease released 2026-12-22T16:01:57Z, renewal stopped. This branch stays as it is for DF135.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128_DF129_DF130_DF131_INTEGRATED, all leases released),
  engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery was needed.
- Candidate engine blob (zeros3.go): 06f0a9744aadab103bf248a870f5113b41c34b73, commit 1392db12fb1e4896a299beed606c26e48242fa2d. Frozen before any held-out
  measurement and unchanged since; the last commit adds only this report, scripts and receipts.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF135: source map and producer sums on the combined tree, then the gates. Interfaces: README.md.
- Nothing pending here. Further work is in IDEAS.md.
