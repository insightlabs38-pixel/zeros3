# LR819 · Charge lifetime-isolated survivor placement for every sealed boundary

Read [MINOS (FAST 2027 prepublication), §§4.1–4.3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
on distinguishing application writes from GC writes and learning
actual invalidation distributions; [DOGI (FAST 2026), §§3–4](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf)
for isolating valid GC relocations from source placement; and
[MiDAS (FAST 2024)](https://www.usenix.org/conference/fast24/presentation/oh)
for the cost of physical group geometry. Do not transfer their
SSD WAF or throughput as ZeroS3 metrics.

Test the much narrower ZeroS3 hypothesis: classify only already
deciding, independently owned compaction survivors by lifetime.
Normal writes and lookup order stay single-stream. A durable
physical counter would seal at partition boundaries, here charged
as separate files, footer bytes and block rounding. Compare recent
application-write intervals against an oracle with exact future
update distance, and the LR817 spotless baseline. Suppress split
if either class holds under 256 KiB; tombs stay with the short
cohort and existing preserve/drop rules remain. Preserve exact
final data decisions through independently replayed groups.
This is a geometry model, not a native format proposal.
