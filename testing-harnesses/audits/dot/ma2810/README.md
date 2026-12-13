# MA2810: independent bounded pack-index staging patch

Use at most 1,024 staged index rows at once for builders with
8,192 or more records. Retain the existing small-pack path.
The new loop feeds the same writer, SHA, incremental CRC and
footer fields in the same byte order. No pack-format change.

The sealed source reproduced the native owner's exact complete
pack SHA-256 for V1's 8,192 authentic compressed archive rows and
V2's 65,536 packed archive slices. Deep verify and signed reads
passed, including the dense format under race. Repack, live data,
duplicate locations, V1/V2 migration, producer identity, and both
Linux architectures passed. Zero-fuzz reapplication exact.
The V1 fixture is run on its own; the V2 default-format tests
must not inherit its forced-V1 test setting.

MA2808 carries the measured dense build allocation and CPU results.
The above single-arm reruns qualify bytes and behavior, not another
speed benchmark. This patch is for normal packBuilder construction,
not the separate active-segment sealer.
