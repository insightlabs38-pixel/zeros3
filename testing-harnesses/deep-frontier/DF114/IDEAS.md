# DF114 ideas (beyond scope)

- Repeated or nearby composed ranges restart nested gzip at the seek index each time (rep 4.3-5.6 ms per 4 KiB,
  ~3 ms of it inflate warm-up). A bounded, immutable decoded-window cache keyed by (rep, seek point) could make
  repeats ~us; F39 measured such a cache hurting sequential 64 KiB, so it needs serial-aware admission.
- With composed ranges, a gzip canonical over a delta now reads ranges in ~5 ms (h-jetty strong) and only whole
  reads pay the re-encode (0.78 s vs CDC). Default still stores large tar.gz opaque (h-jetty 142 MB for 4
  versions vs 43 MB strong; no cross-format sharing): a default admission priced on the new range costs.
