# MA4196: larger disjoint checkpoint windows and a middle geometry

MA4172 isolates logical ZN7 window reduction as the useful factor:
4KiB cold source and calls fell substantially without the small physical
piece call increase. Compare 16K, 32K and 64K element windows at unchanged
physical geometry. Use matched actual disjoint tail slices of the same
immutable Pythia/OLMo checkpoints (verify no overlap with MA4106 by byte
range); much larger tensor/window geometry, not the original tiny cohort.
Separate cache-off and actual 32MiB verified-cache request sequences and CDC
controls; price with the same writer geometry used to publish. Do not force
representation selection. Signed latest plus direct verified historical
bytes, full/wide and tiny-range counts, allocated ext4, ordinary and race.
