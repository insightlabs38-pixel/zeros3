# Primary sources and transfer tests

- [Kipf et al., Waiting to Decompress (CIDR 2026)](https://www.vldb.org/cidrdb/2026/waiting-to-decompress-the-economics-of-llm-based-compression.html)
  ([paper](https://vldb.org/cidrdb/papers/2026/p34-kipf.pdf)). Compares
  a one-time encoding cost with ongoing storage and read cost, rather
  than treating compression ratio as sufficient. Use a dimensionless
  physical baseline and saved bytes per extra measured selector
  second. Their long-horizon LLM results are not our workload.
- [Striking the balance between speed and compression ratio (FGCS
  2026)](https://doi.org/10.1016/j.future.2026.108370). The authors'
  sample-driven workflow compares codec cost with data movement.
  Repurposed here as fixed 3/6/9 records and a staged 3→6 comparator,
  but no import of their lossy scientific codec. Full page limited
  in this environment; official abstract and indexed method excerpt.
- [EAS, adaptive lossless time-series compression (FGCS 2026)](https://doi.org/10.1016/j.future.2026.108742).
  A lightweight per-group decision limits repeated work; transfer is
  to finite record-size groups, not its floating-point mode or timing.
  Reviewed official abstract and method excerpt.
- [Qin et al., compressor-aware quantitative prediction (Sept
  2026)](https://doi.org/10.53941/jaia.2026.100013). Data features
  and codec behavior interact. Use observed actual lengths and
  measured cost, not uncalibrated file-type predictors.
- [Waudby-Smith & Ramdas, Confidence sequences for sampling without
  replacement (NeurIPS 2020)](https://proceedings.neurips.cc/paper/2020/file/e96c7de8f6390b1e6c71556e4e0a4959-Paper.pdf).
  Time-uniform bounds require a valid sampling design and bounded
  observations. Our deterministic representatives and two-pass
  agreement are heuristics, not confidence guarantees. In the random
  stratification stress, count actual regressions and separately test
  the rigorous observation-only [0, logical bytes] interval.
- [Loghub: Open log datasets for AI-driven log analytics](https://github.com/logpai/loghub/tree/dd61d0952749ee7963bde24220d1be5ede023033).
  Fresh confirmation samples add Spark, BGL, Zookeeper and
  Thunderbird at this pinned public revision, independent of LR92
  log families. Mixed log/database shape retains one prior SQLite lane.
