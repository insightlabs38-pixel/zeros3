# DF114 state

- Owner token: df114-0849106653f2 (standalone batch, sequential DF112->DF113->DF114 assignment).
- Baseline: research/next 748c359bbc78c0099baef4b1df999547d66243c1 (DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED).
- Lease: active, expires 2026-12-16T11:30:00Z (UTC), renewed 08:45Z.
- Last checkpoint: composed concat ranges (framed derived children, child range readers, shared work bound)
  replace the toggle; nested gzip/zstd seek index; readSeek composes concat delta bases for bounded ranges;
  touch() prices nested gzip/zstd segments under concat members (h-pb default replans reps -> pins + delta).
- Corpora: dev (F39 reproduction) d-gemj nokogiri-java gems, d-mvn Maven bin tar.gz. Held-out, named here before
  fetching: h-pb google-protobuf x86_64-linux 4.29.6/4.30.0/4.30.1/4.30.2 gems; h-jetty jetty-home 12.0.39-42 tar.gz.
- Part C held-out (named before fetching): h-xfmt jetty-home 12.0.41/12.0.42 .zip from Maven Central, stored next to
  the same versions' .tar.gz (same logical files, different physical encodings). Raw .tar of the same versions is a
  generated control (gunzip of the authentic .tar.gz), labeled as such.
- Remaining work: C identity bound; splice pricing note; producer/TOC; README; gates; publish.
