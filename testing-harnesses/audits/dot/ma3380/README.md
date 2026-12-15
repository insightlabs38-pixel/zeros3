# MA3380: preserve ordinary history decode in the age-selective candidate

MA3377 found no allocation advantage to refactoring the ordinary decoder and
a small directional CPU risk. Restore the exact incumbent function, not a
similar rewrite, while keeping MA3376's selected and skipped row checks on the
published age-filtered path. Gate exact ordering, strict cutoff, floors,
fallback, stored/reopened rows and crash cuts. Stamp and invert against DF103
and prove the ordinary function is literally identical after formatting.
No change to point lookup, bytes, wire, or selection policies.

## Qualification
The ordinary decoder matched **byte for byte** against DF103 after
formatting and stamping. Nine focused groups and nine under race
passed, including mixed ages on real published rows, strict cutoffs,
malformed/ordering fallback, exact archive reads, crash cuts and
snapshot protection. Both Linux builds and zero-fuzz inverse passed.
Keep this standalone age variant in preference to MA3376. It is
independent of MA3371 (different plan scope); MA3387 attests the
same unstamped edits on DF104/105, not a native gate on that owner.
