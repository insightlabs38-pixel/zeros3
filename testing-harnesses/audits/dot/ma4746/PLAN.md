# MA4746: actual GET requests and bytes behind the DF118 cleaner price

Retain the MA4742 real rewrite/grace/signed proof fixture. Compare
cold 16 KiB page cache with read-ahead, cache without read-ahead,
and direct ranges. Use 1/8/24 live members, clustered at front or
evenly spread; count source GETs and response bytes through the
signed endpoint. Control cache knobs only around serial manual
repack; restore before serving and output verification. No production
setting change. Direct may save bytes by increasing requests or
losing useful reuse. Do not infer WAN timing or apply a policy from it.
