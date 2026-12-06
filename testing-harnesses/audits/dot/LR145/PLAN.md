# LR145 active: stable planning charge for serialized timestamp width

DF46 D46-I8 reports maintenance cuts can move because manifest timestamp
fractions have varying widths. DF46 is still active. Inspect those
receipts read-only. Compare four policies with fixed record order:
actual size, maximum legal timestamp width for the unchanged time zone,
1 KiB rounding, and data-only placement. Unlike data-only, an exact
upper charge continues to price manifest bytes without touching
stored manifest bytes, ownership or identities.

Use the actual 44-byte record header and target/tail rule. Test four
geometries, three targets, ten seeds and 16 UTC/offset repeat epochs.
Separate natural and intentionally knife-edge targets; count physical
pack members and charged excess, not estimated compressed data. The
native witness runs both existing ZeroS3 JSON/ZMF2 encoders and
planPackBatches over unchanged logical IDs, verifying parsed bytes
and target-boundary stability. Do not claim fixed-width bytes from a
binary envelope: it still encodes CreatedAt as length-prefixed text.
Do not claim identical wire packs across timestamp changes.
