# LR752: narrow the dictionary proxy to actual preset record eligibility

Same RubikFS-inspired classification as LR751, now at most 4 KiB per
record, applying the engine's 1/16 cutoff and the actual v2 size
charge (two dictionary records, two indexes, alternate copy tag and
a complete pack envelope). Preset data records have no extra
dictionary reference field. These remain fixed-size file segments
and zlib, not the production CDC/DF44 compressor or a packed store.

The CMake negative control in LR751 had only 18 changed records.
Use [Kitware CMake 4.2.3](https://github.com/Kitware/CMake/releases/tag/v4.2.3)
against 4.3.6 for a meaningful alternate family; the pinned
archive digest comes from the publisher's release asset. Both curl
pairs are unchanged controls. Keep calibration prior-only, exact
decode and duplicate-target exclusion. A repeatable win beyond
the plain global preset is the only reason to spend native time
testing type-specific pack formation.

All 48 qualifying size/price arms completed with byte-exact decode.
At zlib level 6 and a 32 KiB context cap, prior-selected grouping
was mixed after charges: global led the older curl pair (865 KB
net versus 745 KB by extension); by extension edged global
on newer curl (917 versus 897 KB); by parent grouping led on the
wider CMake comparison (947 versus 747 KB). On the CMake pair
the better cohort strategy stores about 132 KB of selected contexts
versus 29 KB global, a material extra cold-read working set.
Retain global as the portable incumbent. Only the specific CMake
positive warrants a native transfer check, charging cold reads
and pack fragmentation; the result does not justify a default.
