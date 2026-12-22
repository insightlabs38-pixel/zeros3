# DF131 state

- Status: DF131 active. Integrator/publisher of group DF128/DF129/DF130/DF131.
- Owner token: df131-c5037c1439f3. Lease to 2026-12-22T12:21:23Z, renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED,
  both leases released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: corpora fixed in code/corpora.tsv before any fetch (dev: known families of DF127; hold: seven unseen families, plus
  h-tomcat of DF114 fetch114.py as nested held-out). No engine change yet.
- Remaining: cost map of composed reconstruction reads, mechanism, held-out evidence, report; then wait for DF128-DF130
  READY, integrate, one fast gate, one authority gate, publish to research/next.
