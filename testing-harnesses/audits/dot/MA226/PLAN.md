# MA226 active: size hints for bounded snapshot reads

Base: selected MA225, `0341c4d2d7c6e0b806ea8f881cd89aa916db20adf838b869264249cb28c5a7da`.

MA113 deliberately avoids retaining more than 1 MiB of scratch. This
does not prevent transient geometric growth when scanning large immutable
descriptors. Try reserving a bounded size *hint* from the same opened fd.
No size from JSON or from a path lookup supplies authority. The original
limit+1 sentinel, EOF, error handling, frame decode, CRC, row validation
and retention bound must remain the same. No general-purpose reader change
until native results justify it.

Initial controlled panel: 336 exact reads/decodes and 416 limit/reuse
assertions, plus ordinary directory and missing-file behavior. At 65,536
rows, file input alone used 67.1 MB of cumulative heap; stat-reserve used
16.9 MB; a guarded 4 KiB prefix used 16.9 MB. Read+decode 106.2 to 56.0 MB.
The 4 KiB guard worsened the 32-row read plus decode (1.14× vs 1.00×
identical-stock A/A), so that guard is not the selection.

Native panel: actual catalog walker, exact catalog and ordinary truncated
file diagnostic, six rotating arms (stock twice, eager stat, 4/32/64 KiB
prefixes). Choose by result, not by larger file performance alone.
