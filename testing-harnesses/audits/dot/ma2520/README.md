# MA2520: isolate directory plan reservation before another native patch

MA2517 traded less intermediate representation for speculative reservation
and lost on some inputs. Separate those effects on precise ZeroS3 release
rosters and extreme sharing and disjointness. A/A uses the exact stamped
preview plan builder; variant 2 mirrors MA2517 reservation; variant 3
reserves by the maximum CDC span with no map hint; variant 4 applies the
same conservative hint to both. Identical ordered rows, unique rows and
earliest offsets are mandatory. The phase excludes actual source scanning
and the network; compare footprints rather than assuming a whole-scan win.

Result: 165 timed arms, with exact first-offset maps, unique and ordered
rows in every lane. Conservative reservation helped pathological repeated
rows (43.8 to 29.0 KB), but not the all-distinct wide control (75.8 to
83.1 KB) or either gzip CMake trace (75.8 to 101.5 KB). The aggressive
hint won several small lanes yet regressed both CMake replays and the native
MA2517 control. No single hint policy won the holdouts. Do not promote
fused scanning on this evidence; unrelated commit-row borrowing is
measurably small at current fixture sizes.
