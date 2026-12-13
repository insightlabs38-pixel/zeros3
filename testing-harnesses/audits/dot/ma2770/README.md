# MA2770: six qualified grouped-record changes together

Exact owner source blob `fdb3c553890488ad1c9da2f38c94a96513e60944`;
zero-fuzz reapply of the sealed diff yields
`a4cdb04363f28790acb31140cd0c078c017095db`. It includes the
MA2755 three-change bundle, both MA2762 projections, and the
MA2765 shared-reader append suffix. Apply this alone, not atop
the individual sealed diffs. No format or producer-closure change.

Across 24 interleaved maintenance replays after source history
pruning, exact whole/range output and deep reopen verification
matched. Allocations fell 3.4% on the local-history fixture and
6.6% on libarchive, lower in all pairs; neither triggered a
sustained timing-regression gate. Libarchive CPU/elapsed mixed,
so this is not a whole-store speedup claim. Final group-file
sizes/copy behavior on both fixtures match stock.

The actual short-pin all-live case copied nothing, and the retire
case copied 121,260 bytes while dropping 308 tombs with an exact
reopen. The cross-handle fixture observed all 96 published record
updates and matched 288 signed responses. Three exact record
location/group digest controls for suffix refresh stayed identical.
The separate MA2765 crash qualification is not an additional
claim about every possible combined crash cut.

The composed overlay passed eleven focused race tests including
the signed shared-view test, cross-process grouping and producer
identity. Both Linux architectures build. No full-suite claim.
