# Follow-ons

- Thin verify/import still materializes each base chunk just to check
  readability and exact length. Compare bounded returned bytes with a
  digest-and-observed-length proof using the existing copy order.
- Preserve virtual/representation-backed reads as exact verified
  fallback and never substitute locator metadata or file stat for
  observed content proof. Verify pack codecs and loose copies separately.
- Consider a digest-prefix sort partition without a second full vector
  when all-unique snapshots dominate. Do not add it to this patch.
