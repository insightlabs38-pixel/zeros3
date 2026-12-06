# Literature and applicability
- [Monkey, SIGMOD ’17](https://nivdayan.github.io/monkeykeyvaluestore.pdf)
  shows why a fixed memory budget can allocate more bits per key to
  smaller LSM levels. ZeroS3's false positives hit resident table
  searches here, not a disk access on every hit; timings must be measured.
- [The Value of Adaptivity in LSM Bloom-Filter Tuning, June 2026 preprint](https://arxiv.org/pdf/2606.18138)
  separates policy updates from the natural compaction clock. ZeroS3's
  identical geometry can already reuse/OR filters, so a filter rewrite
  is not always a sunk cost of merging. Our capacity envelope is a
  bounded sensitivity analysis, not a reproduction of their two-clock result.
- [Mnemosyne, SIGMOD ’25](https://cs-people.bu.edu/mathan/publications/pacmmod25-zhu.pdf)
  models nonuniform per-file visits and evolving level shape. We test
  recent/cold positives and shallow/deep sizes separately; the
  Poisson screen approximates ZeroS3's split-block occupancy and
  does not adapt online or use workload hints in the engine.
- [LR129](../LR129/README.md) measured the incumbent OR reuse and the
  build cost of an alternative static filter. All LR130 variants use
  the original block hash, membership checks, and exact native locator.
