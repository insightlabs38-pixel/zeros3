# LR450: accurate charging is a policy change, not a parser refactor

The primary sources in [SOURCES](SOURCES.md) motivate the separate
capacity and physical-layout questions. MA1218 crosses offset rows
with accounting against 3,072 exact signed reads, rather than
transferring eviction defaults point-for-point from another engine.

At 64 KiB, the old cache with a wire charge just below capacity
retained 66,984 modeled source+array bytes. Correcting just the wide
metadata charge made the experiment reload indexes 31 instead of
four times on its two-store test. The compact offset representation
returned the same two residents and four loads at 61,752 bytes
even with fuller charging. In the wider mixed case cache-load counts
were already stable, though modeled retention fell. This illustrates
why just reporting a lookup speed or a tighter budget hides a
tradeoff. Report c.used, residency, misses and origin bytes separately,
keep the byte-identical wire metadata and don't claim an RSS limit.
