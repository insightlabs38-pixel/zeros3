# DF132 state

- Status: DF132_READY. Contributor slot 1 of group DF132/DF133/DF134/DF135. DF135 merges, qualifies and publishes.
- Owner token df132-0bbfb40feab8: lease released 2026-12-22T16:33:26Z, renewal stopped. This branch stays as it is for DF135.
- Baseline pin: research/next 7d140c33f3d0730ef793a643df4e27230477e9d1 (DF128-DF131 complete and integrated, all leases released),
  engine blob ed6336f93d887c5e2a3fd119fdcc7c852a18bba4. No recovery was needed.
- Candidate engine blob (zeros3.go): 30d4ba43b8a7fef58f115ec60c0e4e876a281623, commit d9c2fafc. The second held-out set, its lifecycle, the release histories and the
  final development runs are from this blob; later commits hold report, receipts and scripts only.
- The first held-out set failed on an earlier freeze (README.md); it is fixed and counts as development data.
- Format allocation taken here: pack codecs 8 and 9, store feature `packref1`.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate. The wide pack suites ran on the freeze before the last
  (blob 5b8e6820, differing in two report counters); the affected groups were run again on the candidate.
- Remaining for DF135: source map and producer sums on the combined tree, then the gates.
- Nothing pending here. Limits and interfaces are in README.md, further work in IDEAS.md.
