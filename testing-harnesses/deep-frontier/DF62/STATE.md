# DF62 state

- Owner token: f26030942d671f1ea03980e71d7f0d2e
- Source: research/next c4525522 (DF61 close: DF61_COMPLETE); incumbent engine zeros3.go 8068e977…
- Lease-until: 2026-12-09T23:21:32Z
- Status: active
- Checkpoint: candidate C4 (engine c2f69ce6c4ab4dd1…): C2 + verifyPackExact compares the index during its own scan (no index re-read, no entry copy): 0.59x time, 8.5 MB -> 0.59 MB per 32k-record seal (raw/ab-verify.txt); integrated PUT CPU 0.97 (A/A 1.01). Native reload CPU 0.81 (C2).
- Remaining: A/A control; seal/verify and native open end-to-end; peak heap; MA4-003, LR2-001, writer-side index (D61-I); README/IDEAS; Q1 (race, fuzz, compat, static, source map); close.
