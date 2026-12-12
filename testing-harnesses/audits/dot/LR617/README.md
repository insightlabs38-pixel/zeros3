# LR617: Separate posting geometry from retained directory geometry

[Static integer-index comparison (SEA 2025)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.5/LIPIcs.SEA.2025.5.html)
§§2–5 compares misses and hits separately and charges both retained data
and index overhead on different distributions. It motivates the separate
retained/discarded and skewed/representative conditions in MA1933.
[SuccinctSortedArray (Dec 2026 preprint)](https://arxiv.org/abs/2612.15739)
groups integer widths and isolates exceptions in bounded regions. The
transferable idea is to allow a compact common case without losing exact
worst-case representation. A ZeroS3 directory is a read-only structure
validated against one run; this experiment need not change its wire format.
[RASK (FAST ’26)](https://www.usenix.org/system/files/fast26-zhao.pdf)
is a useful counterpoint on workload-dependent indexing granularity:
a density-specific tradeoff should not be inherited as a default
without a similarity-specific trace.

At 262,144 postings, the existing 12-bit run geometry adds one byte
per posting but removes 245,760 bytes of directory entries (and adds
four header bytes). Its file is only 16,388 bytes larger than the
16-bit geometry; its decoded directory is much smaller. Candidate
query payload and CPU must still be measured, including misses.

An alternative keeps the same 16-bit run bytes and encodes the verified
in-memory directory in groups of 256 entries, with a wide base and
16-bit offsets from that base. Any group with a span above 65,535
uses exact uint32 offsets for that group. The hosted model compares
all 65,537 ordinals on three layouts: payload 262,148→132,102 bytes
with no overflow, 133,126 with one large group, and 136,198 with four.
This excludes object/slice/map allocator overhead and is not a CPU,
cache-residency or full-query measurement. Native exact lookup
measurements are separate.

Two modern counterpoints clarify the next experiment. [Orzo (SEA '25)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.23/LIPIcs.SEA.2025.23.html)
§§3–4 deliberately retain cache-oriented access while shrinking
lower-level samples. [Practical Bit Vectors (ESA '26)](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.8/LIPIcs.ESA.2026.8.html)
§§4–5 benchmark tradeoffs across skewed distributions rather than
assuming all rank/select lookup layouts cost the same.
For ZeroS3, two adjacent start/end offsets are the access unit.
Before taking on rank/select machinery, compare one bounded fixed-width
word read against the more compact two-level structure. See
[MA1934](../MA1934/) for the first native comparison and its
uniform/clustered penalties; the study selects no default.
