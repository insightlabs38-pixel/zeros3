# MA2889 — Qualify independent grouped-authority seal reservation

On closed DF91, reserve the already-validated descriptor count while
reading an ordinary-sized seal, and reserve the exact varint payload
length when serializing the seal list. Keep tiny and unusually large
groups on their original allocation strategy. Do not change the
actual seal/frame/trailer bytes, hash/CRC, publication locks, or
fsync ordering. This independent patch contains no locator changes.

MA2885 measured the read and writer arms separately with native
24,000 record ext4 groups. Qualify the clean reservation pair on
that same exact group-tree digest, with native signed partial ranges,
old/new grouped lifecycle tests, producer identity, race and both
Linux builds. The separate fused writer and reclaim probes remain
experiments.
