# MA122 complete: pack staging ownership and index emission

**EFFECTIVE for correctness and transient allocation.** Separate restartable DEFLATE's writer scratch from the independent DEFLATE trial. Emit the pack index into the writer's current unpublished buffer, accumulating CRC in order before ownership transfers. Both keep the current exact V1 format and codec-selection rule.

**Staging:** one compressor can survive tier changes. The old blocked scratch could alias the staging arena, and an independent fallback attempt could overwrite bytes in a native record that ultimately won. In 3,924 valid-record cases, the selected patch restored all inputs; the frozen stock version failed on 204 of those mixed-mode cases. All other cases selected the same codec and emitted identical bytes. This is a controlled coverage count, not an estimate of production prevalence. Three fixed-mode V1 packs (each 65 authenticated records) match SHA-256 byte for byte.

**Index:** the old finish path allocates 52 bytes per row in a second full-size slice. The selected path fills complete rows in its existing buffered writer; only a straddling row uses a fixed temporary. Exact digests and decoded entries match in 22 independently built sync/async pack geometries through 140,000 entries, including empty packs, exact boundaries and 36 scheduled straddles per worker mode. The slab alternative also matched exactly but retained a fixed extra allocation.

**Quiet finish replay:** 512 entries, 27,362 → 161 B/op; 8,192, 426,124 → 180 B/op; 65,536, 3,408,104 → 228 B/op. The large case median was 4.86 → 4.80 ms including fsync, within noise. Allocation is the reliable result. [Quiet receipts](raw/quiet-index.tsv).

**Staging controls:** bounded budget, lazy output reserve, two-block forecast, and postponed block digests are retained independently. The combined forecast in one fresh 64 KiB all-repeat lane fell from about 77.5 KiB allocated to 13 KiB, but a quiet-head/noisy-tail control grew from about 75.6 KiB to 250.5 KiB. Do not choose a reserve policy just from its average or from the out-of-format capacity stress. These variants are not part of the selected patch.

**Verification:** controlled valid records, full packs, pack index geometry, 3,384 race-instrumented record cases (92 stock-only restore failures), 12 affected root tests, vet and one-file build. [Reproduction](REPRODUCE.md), [next research](FUTURE.md), [stage data](raw/stage-summary.tsv), [index data](raw/index-summary.tsv).
