# MA3134 · Checked history roots on DF95/96-close

Combined the two previously independent DF94 changes by rebuilding
from the exact DF95/96 owner e2a62797, not stacking stamped patches.
Wide persisted base rows (at least 4 KiB) emit roots through the
full checked parser into a private delta. Direct overlay captures
use shared immutable-prefix cancellation only when the two prefixes
share the same backing array and representation hints cannot need
them. Preserve root counts; leave small rows and normal fallback
checks intact.

Normal and race each passed 21 checks, including six exact shared
overlay marks, six wide and three small persisted mark reports, full
graph comparisons, concurrent authority, representation roots and
damage fallback. Producer identity, both Linux builds and exact
zero-fuzz patch reapplication passed. Candidate engine:
c6e235dfd97ad6b7eadfe548397d074c70c133f7.

The measured allocation/timing numbers belong to the respective
DF94 experiments. No new end-to-end throughput claim. This patch
does not include archive point lookup or a namespace lock change.
