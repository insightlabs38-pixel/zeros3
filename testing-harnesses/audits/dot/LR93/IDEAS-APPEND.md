# LR93 follow-ups

- Pursue actual packed-byte estimator regret, not a larger candidate
  search yet. Pricing only dictionary-primed LZRC block payloads is
  not identical to the writer's framed codec/fallback, especially on
  small packs. See NEXT-MA156.md.
- Limit the exact 8-bit dispatch to useful wide tables. For the
  remaining memory high-water cases with >255 records, test compressed
  sparse/skew representations on real high-occupancy inputs rather
  than assuming a map wins. Compact overflow layout remains available.
- A no-dictionary holdout may win simply because a short separately
  written pack amortizes two copies over fewer records. This is not
  proof that the in-pack selection was wrong. Judge same-pack byte
  regret first, transfer tests separately.
