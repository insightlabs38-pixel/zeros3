# DF238 state

- Status: ACTIVE. Contributor slot 3 of group DF236-DF239 (DF239 integrates, qualifies and publishes).
- Owner token: df238-c1faf8072b17. Lease until 2026-12-27T17:59:28Z.
- Baseline pin: research/next b811b52aa4a26b1c205571c9ff08f15621f937ce (DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE DF232_DF233_DF234_DF235_INTEGRATED, all leases released), source 7151b02b, engine blob 1baf52aba7b0f17a40d9b176629462465becff13.
  Pin gates (DF235 raw/gate.txt): fast PASS 569 s, then authority PASS 2325 s, on 7151b02b (host ~2.5x slower, A/B shows no code cost).
- Predecessor slot DF234: READY dc19df41, released, integrated at the pin. No recovery needed.
- Supplementary (owner, DF238 only): investigate whether workspace and branch dependency tracking can reuse the dependency-lifetime mechanisms of derived computation; DF208 lets automatic retention remove a branch's required merge base; preserve it where it fits, without retaining unneeded generations.
- Remaining: cost map, selection, implementation, tests, measurements, report.
