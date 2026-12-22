# DF130 state

- Status: DF130_READY. Contributor slot 3 of group DF128/DF129/DF130/DF131. The integrator DF131 merges, qualifies and publishes.
- Owner token df130-796d235040fe: lease released 2026-12-22T10:55:38Z, renewal stopped. This branch stays as it is for DF131.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED), engine blob
  ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery was needed.
- Frozen engine: blob bb659a72df2368998c6bf7cb35d21bbd14b45c03, commit 62d1959f58bdd8f777da3dd53db38a5d1d27e6fb. It was frozen before the held-out set was fetched and has not
  changed since; the last commit adds only this report, scripts and receipts, and moves the lab benchmark out of the root.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate. DF131 qualifies the combined tree.
- The wide suites (raw/suites.txt) ran one engine edit earlier (3d441e7c); the paths that edit touches were run again on the frozen engine.
- Remaining for DF131: source map and producer sums on the combined tree, then the gates. Contract and interfaces: README.md.
- Nothing pending here. Further work is in IDEAS.md.
