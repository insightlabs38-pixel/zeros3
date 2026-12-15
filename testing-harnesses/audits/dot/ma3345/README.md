# MA3345: DF103 fully protected prune selector

Standalone engine `b7bffb249de3940aff4a02898c81acc7c5a22baf`
from DF103 close. If KeepLast covers the entire slice, there
are no candidates for an age filter to remove. Return before
copying/sorting. All other paths still return owned slices and
use the original sort and strict age comparison.

Six ordinary/race groups passed, including zero allocation
on the protected selector, correct selected/scattered order,
and native protected plans with and without age filters that
wrote zero frames and reopened to the same history.
Exact source inverse and both Linux builds passed.

[MA3330](../ma3330/README.md) priced the real older-owner
planning allocation benefit. No current-owner timing claim.
