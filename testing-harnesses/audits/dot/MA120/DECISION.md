# MA120 candidate checkpoint

The common direct lookup structure was a poor fit. A second candidate places the first matching reverse tag and its shift in the same byte. It took 0.81–0.93× stock encode-route replay on four authentic traces, with identical return/overflow behavior including reserved negative table tags. The forward lookup stays unchanged. Flat ordered table-routing data holds 118 ordinal bytes plus the fixed address index and is borrowed only internally, retaining candidate and readiness semantics. It eliminates allocator activity in the actual set construction path. Early width cutoff preserves the inclusive coded-width thresholds.

Selected candidate also **excludes** a narrow cloned layout and the larger direct layout selector. Only 13 of 56 observed widths fit the all-narrow form; the clone took several times longer on the narrow benchmark pair. Fixed forward decode, generalized reverse table, width masks and direct column selectors have preserved negative or mixed receipts. All test variants rebuild native source and have independently measured scopes.

The candidate parser matches the old body on 4,800 generated width/row/header combinations, 7,150 forward/reverse edge route cases and all 56 real assembly layout tables. Broader native receipts and race/fuzz are required before selecting it. No end-to-end speed claim yet.
