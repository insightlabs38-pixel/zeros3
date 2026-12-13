# MA2845: decode adjacent pack fields together without changing a byte

Compare loading the two 32-bit lengths in one 64-bit word, and the codec
plus zero-reserved bytes in one 32-bit word, against the pinned stock
decoder. Keep CRC, header/footer, length bounds, contiguity, duplicate
checks and exact original bytes. This is a compatible scanner-only
candidate, not the earlier format experiments.

Use the real native locator worker as the preflight oracle. Compare
decode-only and decode-plus-locator formation on the source-native V2
raw cohorts and real V1/V2 compressed packs. No speed claims before
paired results and an independent qualification.
