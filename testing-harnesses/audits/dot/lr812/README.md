# LR812 — Hold grouped-rewrite generation sorting

[DisCoGC (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/bian)
distinguishes stale-byte reclamation from live copying in ByteDance's
append-only store. Its discard mechanism is not available to ZeroS3's
current group semantics. [XLL (NSDI 2026)](https://www.usenix.org/conference/nsdi26/presentation/shawger)
shows that existing logs can sometimes avoid redundant writes, in a
different consensus context. Test the narrower proposition: reorder
only already-selected grouped-authority survivors by known generation.

The hosted deterministic model used 50,000 keys, updates and tombs,
uniform/stable-hot/rotating-hot traces and three independent seeds.
The current DF91 75% live threshold and 50% sensitivity were modeled;
final group replay independently matched every live key and generation.
At 75%, survivor sorting altered copied bytes by less than 1% and
retained allocated-byte models by less than 0.5%. At 50%, some rotating
traces retained less but copied up to 6.9% more. No semantic change or
generation sort. Modeled block rounding and frame sizes are not
physical measurements; the existing native compactor stays unchanged.
