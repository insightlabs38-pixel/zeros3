# Sources and transfer
- [Graf and Lemire, Binary Fuse Filters](https://arxiv.org/pdf/2201.01174)
  explain segmented peeling and load-factor tradeoffs. Our initial
  approximation is not their algorithm. The measured reference is the
  [pinned upstream Go implementation](https://github.com/FastFilter/xorfilter/tree/3fd77f5b8c192b69ce1169d68beaafae13c48481).
  Its reusable builder explicitly owns the backing array until the next
  build; the warmed test clones fingerprints and checks old-key survival.
- [Dietzfelbinger et al., JACM 2026 Ribbon](https://publikationen.bibliothek.kit.edu/1000191446/177619178)
  contrasts static construction space and retrieval time. A Ribbon port
  is not warranted until the level's rebuild/lookup mix can pay for a
  static structure. This batch did not implement Ribbon.
- [Blocked Bloom Filters with Choices, 2025](https://arxiv.org/pdf/2501.18977)
  motivates balancing occupancy. The simple two-block approximation
  in this study always checks both candidate blocks; it is not a
  reproduction of every optimization or threshold in that paper.
- The exact incumbent path is ZeroS3's 256-bit split-block Bloom
  filter followed by full-digest locator search. Its conditional
  OR merge is plausible only for identical geometry. No new
  filters take part in authentication, admission or persistence.
