# LR809 — Byte-offset resident bucket boundaries on native runs

Kept one 32-bit base for each 32 original bucket ends, plus one
byte per end when every offset fits. Reconstructed every original
boundary and matched every fingerprint span on absent, mixed and
existing keys. A wide synthetic offset verified the narrow-table
fallback. The original run files and CRC checks are untouched.

A naturally persisted 1,048,576-row run moved from 1,048,580
resident bucket bytes to 294,917 (72% smaller). Including unchanged
fingerprints, that is 3,145,732 to 2,392,069 bytes (24% smaller), before
pack descriptors. Large mixed/existing span CPU was 0.786×/0.853×
flat, all seven paired wins; the small lanes were near parity.
These are fingerprint-span kernels, not signed object reads.
[MA2879](../ma2879/PLAN.md) tests full typed runtime lookup paths.
