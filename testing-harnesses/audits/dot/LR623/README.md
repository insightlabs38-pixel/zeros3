# LR623: Reuse verified bundle metadata before changing the format

- [GogetaFS, FAST ’25](https://www.usenix.org/system/files/fast25-pan.pdf)
  separates duplicate metadata maintenance from payload processing.
  ZeroS3 does not need its persistent mapping format to test duplicate
  work in one export. Keep snapshot identity and publication unchanged.
- [SkySync, FAST ’26](https://www.usenix.org/conference/fast26/presentation/zhang-zhihao)
  reuses storage-layer integrity metadata in delta generation. In a
  ZeroS3 bundle this motivates reusing a validated manifest's semantics,
  not trusting an unchecked reread. The record SHA must still match and
  the whole bundle and each required chunk remain authenticated.
- [Typhoon, 2025 technical report](https://irl.cse.tamu.edu/people/zelun/papers/bigdata2025-tr.pdf)
  motivates measuring memory, locality and skew separately when sorting.
  MA1962 tests one bounded, in-place first-byte partition plus exact
  byte sorting, not the paper's virtual-memory or SIMD implementation.

Audit scopes:
1. Legitimate bundle verification: defer diagnostic formatting on the
   successful path; right-size the plan-bounded payload scratch; and
   independently compare reader buffer sizes. Track read calls versus
   returned bytes and compare emitted chunks, not physical disk traffic.
2. Compare checksum-verified manifest reuse in full, legacy delta, and
   changes-only export. Preserve snapshot identity, each header, footer,
   encoding and byte order. The emit pass can avoid reparsing the same
   checked SHA only after the exact target plan has been validated.
3. Test archive plan sorting under high uniqueness, repeated digests,
   mixed chronology, and synthetic prefix concentration. The output
   contains full ordered digests and lengths, not fingerprints.

Hosted partition oracle: 16,400 valid shape cases, 975,927 exact
ordered rows. Native bundle, sorting and emit experiments follow.
