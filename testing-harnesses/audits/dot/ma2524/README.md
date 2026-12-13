# MA2524: clean composition of the two unchanged-wire batch candidates

Compose exact namespace set reuse (MA2515) and typed describe assembly
(MA2521) on already sealed MA2510. Remove the typed assembly's test-only
selector, retain its fallback for ordinary writes, and keep all destination
projection proposals separate. Test signed overlap, per-file and shared
failure fallback, the established commit formatter and Verify interaction.
No reason to rerun the already recorded standalone measurements. This
is a local exact combined-preview check, not a merge or new source stamp.

Result: six focused and three race groups passed together. The exact
code-only composition is db1979ae1cf0ef5a9f82c73ad38bda75a64a05ae.
It composes the earlier three-way preview with the unchanged-wire DF86
changes, not the optional destination projection or body-retention
experiment. MA2527 handles portable metadata separately.
