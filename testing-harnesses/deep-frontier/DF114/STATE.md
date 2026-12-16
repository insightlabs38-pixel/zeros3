# DF114 state

- Owner token: df114-0849106653f2 (standalone batch, sequential DF112->DF113->DF114 assignment).
- Baseline: research/next 748c359bbc78c0099baef4b1df999547d66243c1 (DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED).
- Lease: active, expires 2026-12-16T10:00:00Z (UTC), renewed 08:23Z.
- Last checkpoint: claim. Reconnaissance: F39 ring sizing is present (DF107); F39 composed concat ranges and nested
  gzip seek index are not (concat ranges with derived members fall back to whole reconstruction unless the
  ZEROS3_CONCAT_TREE_RANGES toggle selects the unframed tree path).
- Corpora: dev (F39 reproduction) d-gemj nokogiri-java gems, d-mvn Maven bin tar.gz. Held-out, named here before
  fetching: h-pb google-protobuf x86_64-linux 4.29.6/4.30.0/4.30.1/4.30.2 gems; h-jetty jetty-home 12.0.39-42 tar.gz.
- Remaining work: A cost map on nested histories; B one composed concat range traversal (framed derived children,
  child range readers, shared work bound) replacing the toggle; nested gzip seek; D splice/concat read pricing;
  E lifecycle; README; gates; publish.
