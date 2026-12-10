# MA1099: direct compact parse without a full temporary segment array

The compact serving lane uses the same recipe grammar, header/size checks and exact member reference validation. It emits compact index rows directly and checks member references without segment expansion. Ordinary callers still get the original typed rows; both compact lanes use the same selective replay.

- The two wide fixtures spent 52.2% of the full parser's allocation across all rotated rounds; the narrow V2+Brotli fixture spent 70.4%. CPU remained mixed. This is a cold parse allocation gain (−48% wide), not a throughput claim.
- In the signed four-root mix, allocation fell to 50–52% of uncached (convert-after-full-parse: 55–57%), with the same 28/32 hits and retained charge. Native hard-window parity, explicit sidecar structures, exact signed ranges, and all four scoped race tests passed.
- No format or generic cache limit change; not a production default. Separate follow-ups check simultaneous cold fills and explicit layouts encoded by valid producers.
