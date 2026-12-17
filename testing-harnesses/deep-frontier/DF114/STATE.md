# DF114 state

- Status: COMPLETE. Owner token df114-0849106653f2; lease released at close (no successor claimed).
- Baseline: research/next 748c359bbc78c0099baef4b1df999547d66243c1 (DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED).
- Tested SHA: 903ddc9d74d6b1fce6af03b778d94a14bab15892. validate.sh fast PASS 140 s; validate.sh authority
  (non-race) PASS 860 s: strict 2589 selected, 0 failing; native lane 124 selected, 0 failing (raw/qualification.txt).
  One attempt each; no failed gate attempts.
- Corpora: dev d-gemj (F39 reproduction); d-mvn fetched, not used. Held-out, named here before fetching: h-pb
  google-protobuf x86_64-linux 4.29.6/4.30.0/4.30.1/4.30.2 gems; h-jetty jetty-home 12.0.39-42 tar.gz; h-xfmt
  jetty-home 12.0.41/12.0.42 .zip beside the same tar.gz. The generated raw .tar control was not run (the authentic
  pair settled identity).
- Published to research/next by non-forced fast-forward with the DF114_COMPLETE commit.
