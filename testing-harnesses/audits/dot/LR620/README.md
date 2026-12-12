# LR620: An extra historical slot did not improve release deltas

[Cross-Backup First (2026)](https://www.mdpi.com/2079-9292/15/20/4712)
finds a backup-chunk benefit from preferring past generations.
Test that transfer under a four-encode cap with ZeroS3's existing
region ranking and exact single-base engine on [nginx releases](https://nginx.org/en/download.html)
and [curl releases](https://curl.se/docs/releases.html).

Eight official release archives, C/header files of 8–128 KiB,
deduplicated by full content hash. Fixed SHA-order target cap;
a release excludes future candidates. Compare normal top four,
reserve one slot for a past release if none is in top four, and
reserve one slot for the best past same-path member. Do not
increase the trial cap. Reconstruct every exact tested delta.

- For 322 changed paths, stock already chose a past same-path
  base in 318 cases. Neither reservation changed a shortlist.
- For 31 new paths, the past-release reservation changed eight
  shortlists, but no selected envelope bytes or reference totals.
- Both project histories had unchanged best encoded bytes in
  every reported release/lane. Do not add a candidate policy.

This is an exact logical envelope comparison, not measured
physical storage, admission, restore I/O or retention cost.
The identical corpus hashes are pinned for reproducibility.
Next research: test a smaller encoding budget on promising first
trials, with an independent history and measured losing tails.
