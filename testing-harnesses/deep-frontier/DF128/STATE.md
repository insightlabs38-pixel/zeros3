# DF128 state

- Status: ACTIVE. Contributor slot 1 of group DF128/DF129/DF130/DF131. DF131 merges, qualifies and publishes.
- Owner token: df128-05f69faa7930. Lease expires 2026-12-22T13:55:26Z (UTC); renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126/DF127 complete and integrated, leases
  released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Corpora: code/corpora.tsv, dev and holdout fixed before the first run. Holdout NOT fetched yet; do not tune on it.
- Tools: code/lab.py (instrumented copy of the engine), ev.py (repeats by content identity), life.sh + sumlife.py (DF125's s3panel
  life lane), mkstore.sh + plan.py (one-shot plan A/B), trials.py (estimate against envelope).
- Cost map at the pin (dev life lane): 60 CPU-s in slices; index builds 18% (two thirds repeats), matching 12%, trial encodes 7%,
  solver 10%, final LZRC encodes 9%, decoding for planning about 4%. DF125's 15% / 14-17% are not the current numbers.
- Done in zeros3.go: (1) position-stepped COPY index (dwDcoreLocalParams, matchStep); (2) outside components unpriced in online
  slices (extOnly); (3) raw chunk prices kept in the plan cache (kind H, keepPrices); (4) chunks priced once, fingerprints
  survive a missing price; (5) format verdicts remembered (sniffRep, sniffNoModel). Tests zeros3_df128_test.go.
- After (1): dev life maintenance CPU 57.2 -> 49.8 s, authoritative -0.8%. After it a persistent index could save 1.6 of 51 s: rejected.
- Rejected: dropping trials by estimate (envelope/estimate 0.32-1.30; 9 of 14 selected trials are over 1.1x the best estimate).
- Remaining: finish focused suites (normal, retire-all), A/B of (2)-(5), quiet and media-heavy stores, restart, held-out, README.
