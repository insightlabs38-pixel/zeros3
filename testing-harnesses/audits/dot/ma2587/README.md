# MA2587: honor each source file's provisional scan charge

The directory scanner captures an initial size to place a file in
its window. Even with prospective window admission, a source
that grows during scanning can exceed the modeled size and
create a larger plan before a later mutation check. Limit that
file's scan to the provisional size plus one EOF-disambiguating
byte; reject size drift without handing any plan into negotiation.
Ordinary single-file/solo sync is untouched. Same-size edits
still use the existing content and metadata checks.

Test exact chunk plans for unchanged files, bounded growth
and early truncation, plus native signed window, fallback and
mutation tests. This is a per-file scan bound, not yet a new
window partition rule or full heap guarantee.

All four focused and two targeted race groups passed.
The bounded scanner returned identical ordered chunks and hashes
on every unchanged file. Growth consumed exactly provisional
size + one byte and retained no plan; truncation and the large
expected-size overflow guard failed without a plan as well.
Real signed window, ordinary mutation and fallback controls
remained exact. No production directory scale or wall-time claim.
