# DF107 state

DF107_READY

- Owner token: df107 integrator lease held for integration (DF107 odd integrator and sole publisher; DF106 even
  contributor, DF106_READY 2392cf5ef, candidate 52f2bf7d).
- Baseline: research/next b82b981af56f90bbc8201e3eb055948b738b2ffa (DF104_COMPLETE DF105_COMPLETE DF104_DF105_INTEGRATED).
- Candidate: bcc5252de (research/df107; engine as measured on held-out = b17f28f4b plus gofmt and regenerated
  identities). Commits after it change only DF107 state and report files.
- Lease: active, expires 2026-12-15T16:00:00Z (UTC).
- Receipts on the candidate: focused DF107/B8/B3/codec/seek/optimizer suites PASS; targeted race PASS
  (raw/tests/race.txt). Gates run once on the combined candidate (research/df106-107-integration).
- Remaining work: held-out h-wheel reads (report only); integrate DF106_READY on research/df106-107-integration,
  regenerate identities, interaction tests, validate.sh fast and authority once each; publish; close.
