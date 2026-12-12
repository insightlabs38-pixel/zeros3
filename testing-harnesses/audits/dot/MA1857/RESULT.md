# MA1857: Reuse local raw reads in two independent deep verification passes

Native DF79 with already-qualified raw buffer support, applying scratch
only to the deep reachability worker (verifies and discards each record)
or the whole-object worker (consumes each record in the object digest),
then both. The reads, per-record and whole-object digests, and existing
remote and pack checks still execute. No optimistic validity shortcut.

Three rotated comparisons per shape; reports serialized identically
and 144 signed after-verification ranges were exact. Counts include
the one implicit native manifest pack as well as fixture data packs.

| Normal full deep Verify | Incumbent | Reach only | Whole only | Both |
|---|---:|---:|---:|---:|
| 21 packs, 4 KiB raw: allocated MB | 25.00 | 15.67 | 15.67 | 6.26 |
| 17 packs, 64 KiB raw: allocated MB | 80.08 | 42.48 | 42.48 | 4.85 |
| 21 packs, 4 KiB DEFLATE: allocated MB | 24.65 | 24.65 | 24.65 | 24.69 |

Raw median process CPU went 25.5→19.2 ms and 81.5→68.0 ms respectively.
Wide DEFLATE and small DEFLATE controls have no comparable allocation
benefit. No on-disk, remote I/O, or peak-RSS claim. Both raw passes account
for real allocation, but must continue to verify independently.

Reproduce from MA1826, the adjacent generator/test/launcher and LR596
corpus. The clean local-only patch and compressed continuation are
separate from this test-only checkpoint.
