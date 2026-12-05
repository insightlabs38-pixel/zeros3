# ZeroS3 Dot research state

- MA86 ACTIVE: closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b lines 123106–124265. Aggregate replay limits, read-only capability classification, and exact SST reconstruction/encoding.
- Phase A: 21 exact native SST representations; geometry-prefetch prototype cut input bytes nearly in half on SQLite Zstd. Integrated qualification remains in progress.
- LR51 EFFECTIVE: separate BF16 exponent format prototypes plus an exact same-wire native shuffle patch, with negative geometry/XOR controls. MA85 EFFECTIVE 09e3777e21ee5d76f9880f86bc2ce95dc22b0621.
- MA87 starts at DF40 124266 SST family/footer. Publish only on audit/dot.
