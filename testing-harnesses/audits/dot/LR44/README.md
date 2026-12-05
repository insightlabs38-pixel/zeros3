# LR44: compact authenticated translation metadata

**PROMISING_NEEDS_VALIDATION** for a new opt-in encoding, not a default or a
format-limit change. Ten full primary papers verified, seven native recipe
families, six verified scratch pack comparisons. DF39 a87a40f2. See
[primary sources](SOURCES.md) and [reproduction](REPRODUCE.md).

- **Packed monolithic cost:** Go-source expanded metadata was
  534,036→92,574 B, including the old 394,783 B of textual frame headers.
  The same compressor produced 53,678→31,778 recipe B. On the deliberately
  wide 3,072-frame raw case, the conditional duplicate digest saves exact
  bytes without dropping any check; checked recipe parsing
  18.71→0.527 ms and 4.48→0.97 MB allocated (compressed comparison).
- **Native storage survives the proxy:** identical verified data members in
  the actual native compressor and pack writer reduced allocated pack
  bytes 1.4–6.0% across six fixtures. Go source 339,968→319,488 B,
  gofmt 573,440→552,960 B. Direct packed plaintext usually gave equal or
  better stored allocation than an independently precompressed inner recipe.
  No claim for real disks, remote traffic, archive-wide physical savings,
  or a change in output compression.
- **Native cold plan:** read the entire representation through the real pack,
  verify its digest, bind metadata and return exact 128-byte slices. Go source
  6.64→0.99 ms and 2.14→0.53 MB allocation; gofmt 5.58→0.88 ms. Four
  checked fixtures, warm OS page cache, no retained decoded plan.
- **Measured frontier, not relaxed limits:** native compiler rejects 2,050
  frames once the legacy recipe crosses the direct cap (272,701 B, despite
  only 2.68 MB expanded). The lab codec fits that plan in a 147,085 B recipe
  and 217,160 B complete representation. It round-trips the exact archive
  through an actual native pack. At
  3,278 frames, compact recipe 238,772 B still fits, but complete representation
  is 350,635 B: indirect layout would be needed. Above 4,096 DEFLATE blocks
  the native parse still refuses; we did not alter any engine bound.
- **Paging is conditional:** 64-frame groups read 6,538 B instead of
  107,666 B in the wide compressed packed control, at one extra page lookup.
  On Go source the compact uncompressed monolith still beat paging on CPU and heap, and 64-frame paging charged 4,096 extra
  allocated pack bytes. Directory or touched leaf damage fails closed; a missing
  untouched page fails whole proof even if earlier ranges remain exact.
- **Negative controls:** the same-wire specialized JSON decoder was exact but
  on the wide recipe increased median parse time from about 18.3 to 27.7 ms
  and allocation from 4.49 to 5.48 MB. Repeated table interning added overhead
  on the measured native plans; no dictionary policy was promoted.

All alternate recipes are test-only and retain the stock semantic validator,
full member digests, exact frame checks and full target SHA. No default or
protected-branch edits. Migration, negotiation, malformed-case production
surface review and independent corpus/storage qualification remain open.

The integrated exact/pack/bounds suite passed. Alternate packed bounds executed
433,216 fuzz cases in a 20 s targeted run; no failures. The pack and malformed
page controls are not a migration or deployment qualification.
