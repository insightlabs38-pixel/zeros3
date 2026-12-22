# DF128 state

- Status: ACTIVE. Contributor slot 1 of group DF128/DF129/DF130/DF131. DF131 merges, qualifies and publishes.
- Owner token: df128-05f69faa7930. Lease expires 2026-12-22T14:25:54Z (UTC); renewed before expiry.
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
- Also: (6) the windowed path (contents over 32 MiB) matches through the same stepped index; (7) the framer cuts frames from sized
  buffers; (8) 16 slots a window (repetitive JSON programs -9%).
- Dev, base -> candidate n4: life maintenance CPU 59.7/61.3 -> 41.9/45.4 s, peak RSS 455-466 -> 367-383 MB, authoritative 67.9 ->
  67.3 MB; versioned directories 54.9 -> 43.9 s; store with 1 GB of media, restart 7.4-8.1 -> 3.6-4.1 CPU-s, 2434 -> 334 MB read.
- A persistent index could save 1.6 of 51 s after (1): rejected. Dropping trials by estimate: rejected (envelope/estimate
  0.32-1.30; 9 of 14 selected trials are over 1.1x the best estimate).
- FIRST HOLDOUT FAILED (raw/plan-hold1.jsonl): one-shot planning CPU +13% (79.9 -> 90.6 s) on bundled JS: 16 repeats a window were
  verified at every position. Fixed: 8-bit side checks in the table entry, 8 slots, load 2/3. That set is now development data;
  a second set is fixed in corpora.tsv before its fetch. Same set now: CPU 80.9 -> 75.4 s, planned bytes -1.0%.
- Remaining: focused suites (normal, retire-all), race on parallel pricing/indexing, held-out runs, README, READY.
