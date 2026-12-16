# MA4232: explicit run/padding reconstruction dominates remaining parser allocations

Rate-one Go allocation profiling on the immutable MA4216 patch,
using the same 192/768-column fixtures and byte-exact checks.
The direct parsed call path accounts for 3,093,423 allocation
objects in the aggregated fixture. The explicit run/padding parser
is charged 2,498,451 of them (80.8%). The standalone page-header
parser is 383,616 (12.4%), and the rest goes to recipe/parser work.
The explicit helper also accounts for approximately 0.38 GB of the
0.55 GB captured on the direct path.

These are caller-filtered profile totals over the entire run,
including repeated wide probes, and are not per-object or live heap.
The direct and serialized arms have dissimilar counts of calls,
so profile totals should not be compared as per-call savings;
the allocation count controls independently reproduce
57,478→28,738 and 63,240→31,619 from MA4216.

Prioritize materialization in the explicit layout parser rather than
a page-pointer arena. Next factor bounded padding reserve, short
header/pad representations, and unchanged parsing bounds as separate
controls. Rate-one elapsed time and raw private-path profiles are
intentionally not published.
