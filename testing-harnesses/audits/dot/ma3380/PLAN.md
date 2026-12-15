# MA3380: preserve ordinary history decode in the age-selective candidate

MA3377 found no allocation advantage to refactoring the ordinary decoder and
a small directional CPU risk. Restore the exact incumbent function, not a
similar rewrite, while keeping MA3376's selected and skipped row checks on the
published age-filtered path. Gate exact ordering, strict cutoff, floors,
fallback, stored/reopened rows and crash cuts. Stamp and invert against DF103
and prove the ordinary function is literally identical after formatting.
No change to point lookup, bytes, wire, or selection policies.
