# MA2738 exact-filter and amortization gate

Publication already scans the entire pack registry to prove that a new
tier/ID is unregistered. Test an immutable negative hint only for a
known pack-table prefix. A positive hint still scans exact identity
and retirement state; negatives still check the unfiltered suffix.
Dropping the hint after a changed prefix is mandatory. Exactness tests
cover all 65K stored hints, tier differences, suffix duplicates, a
retired identity republished, and a changed segment descriptor. Exercise
2,080 ordinary published pack files and reopen every payload, then run
the same focused cases under race.

Measure steady-state 90% new/10% known identity cost, construction
time and resident bytes separately. If worst synchronous build is
material, retain as a prototype and evaluate lock spikes before any
integration. There is no new file format and no trust in false positives.
