# DF114 state

- Owner token: df114-0849106653f2 (standalone batch, sequential DF112->DF113->DF114 assignment).
- Baseline: research/next 748c359bbc78c0099baef4b1df999547d66243c1 (DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED).
- Lease: active, expires 2026-12-16T12:00:00Z (UTC), renewed 09:08Z.
- Last checkpoint: composed concat ranges (framed derived children, child range readers, shared work bound)
  replace the toggle; nested gzip/zstd seek index; readSeek composes concat delta bases for bounded ranges;
  touch() prices nested gzip/zstd segments under concat members (h-pb default replans reps -> pins + delta);
  C: strong stores the h-xfmt zip as a delta over the tar.gz's splice canonical (+0.58 MB); zipAhead.cover
  stops the batched ZIP window thrash that re-produced that base (zip whole 3.2 -> 1.5 s).
- Corpora: dev (F39 reproduction) d-gemj nokogiri-java gems, d-mvn Maven bin tar.gz (fetched, not used). Held-out, named here before
  fetching: h-pb google-protobuf x86_64-linux 4.29.6/4.30.0/4.30.1/4.30.2 gems; h-jetty jetty-home 12.0.39-42 tar.gz.
- Part C held-out (named before fetching): h-xfmt jetty-home 12.0.41/12.0.42 .zip from Maven Central, stored next to
  the same versions' .tar.gz (same logical files, different physical encodings). Raw .tar of the same versions is a
  generated control (gunzip of the authentic .tar.gz), labeled as such: not run, the authentic pair settled identity.
- Remaining work: freeze; validate.sh fast + authority on the frozen tree; DF114_COMPLETE publish.
