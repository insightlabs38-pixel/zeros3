# LR805: A causal novelty gate is not enough to select retention placement

At the time a known long-retention root arrives, compare the stored-byte
weight of its physically absent digests to its full deduplicated weight.
The **unique** variant opens a distinct stream only at or above 75%.
The **evidence** variant also requires a previously observed ingest above
the same threshold. These pilots never use future releases or move a
resident record to a new stream just because a later alias pins it.

1,080 controlled replay rows over the existing native-priced curl and
libarchive fixtures. FIFO, fixed-role placement and the prior online
variant reproduce all their corresponding LR803 rows exactly. The
prior fixed victim rule, real record framing and identical open-head
and rewrite-budget contrasts are unchanged.

- The novelty gate tied FIFO in all 36 late-alias comparisons at equal
  open budgets, avoiding the fixed-role policy's locality/footprint
  trades. It did not recover savings after a late alias.
- It kept the six equal-budget wins for known-pinned saved libarchive
  gzip. The stricter gate kept only two; at 4 MiB it turned avoided
  rewrites into extra rewrites despite a smaller final modeled footprint.
- The simpler gate did not cure the 4 MiB curl tree workload: it still
  modeled 2.34 MB more rewriting than FIFO. On the libarchive tree
  it increased final footprint by 2.24 MB versus FIFO.
- The stricter gate kept all the tree controls at FIFO, but that alone
  is not enough to make it the default after losing archive wins.

No default change. This model uses exact record pricing but does not
measure classification CPU, physical block usage or request latency.
Release chronology comes from the real inputs; retention labels are
controlled. Raw replay is preserved as a deterministic gzip artifact.
