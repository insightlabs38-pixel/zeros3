# LR828 · Separate heap sizing from migration policy

Go's [GC guide](https://go.dev/doc/gc-guide#Memory_limit) defines its
soft limit using runtime-managed memory, not just live heap, and
explains why tight limits escalate GC work. The
[Green Tea write-up](https://go.dev/blog/greenteagc) helps separate
marking locality from the amount of surviving data.
[HATS, FAST 2026](https://www.usenix.org/system/files/fast26-ren.pdf),
§§3–5, reinforces measuring compaction cost and competing requests
independently; its distributed scheduling policy does not map to
an exclusive ZeroS3 migration.

Use small MA2957 sampled heap deltas per serialized byte to form
a min–max band; compare to MA2958's separate, same-family 16,384-row
holdout. The retained estimate 58.24–59.97 MB contains 59.49 MB;
direct estimate 1.59–3.60 MB contains 2.99 MB. This bounds this
fixture's sampled deltas, not RSS, concurrent service behavior,
runtime-managed bytes, or the time/GC crossover across inventories.

The same model predicts that an 8 MiB prefix avoids roughly 2,488
rereads in this 16k uniform-width case, not most of the second
pass. At 32 MiB it avoids roughly 9,953 but uses much more
headroom. This is logical file work; cache and physical media
are not measured. MA2960 measures the 8 MiB arm natively.
Run `python3 lr828/compare.py` from the recovered workspace.
