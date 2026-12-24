# DF165 state

- Status: ACTIVE. Contributor slot 2 of group DF164/DF165/DF166/DF167. DF167 integrates, qualifies and publishes.
- Owner token: df165-bedf1930da48. Lease expires 2026-12-24T10:17:30Z.
- Baseline pin: research/next 0ab0dc7fa6a5f21f1a4523e0207c39d30c2da0b4 (DF160_COMPLETE DF161_COMPLETE DF162_COMPLETE DF163_COMPLETE
  DF160_DF161_DF162_DF163_INTEGRATED, all leases released), engine blob 24ce0cc20ce24b858abfdddd02d7885196651f6f.
- Predecessor slot DF161: READY d2efdb8c, lease released, merged in the pin. No recovery was needed.
- Done: engine (frozen, blob in code/HOLDOUT.md), tests, docs, lab. A first held-out start was stopped unread: an aborted build had written
  into its stores.
- Remaining: code/holdout.sh (running from clean stores; results in /tmp/w165, copy to raw/), code/mutants.sh, code/t.sh raw/tests.txt, README, IDEAS, READY.
