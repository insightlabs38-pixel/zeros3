# Bound verification read allocations without changing checks

Region lengths are already known. Compare the incumbent growing
IO reader to direct bounded reads and reusing one scratch region
across files. For end lengths above 2 MiB keep the original path.
Preserve short EOF handling, record CRC/parser/body equality checks,
both seal rosters, sorted reports and exact original group bytes.

Exercise real source-derived release fixtures and 1,536 actual
short objects with both shallow and deep whole-store controls.
A separate native 56K-record default-target store tests group
verification at realistic group widths without pretending its
synthetic referenced chunks make a valid whole store. Rely on
focused B9 regular-operation tests before recommending a patch.
