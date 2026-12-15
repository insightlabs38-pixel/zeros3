# MA3340: fixed encoder tables, native trial

Precomputed copies and borrowed tables passed 2,304 exact
forced/natural and dictionary comparisons in both ordinary
and race. Independently checked all 286 used literal/length
and 30 distance symbols. The native fixed-tie integration
test and short output-limit checks passed in both lanes.

Four interleaved rounds, milliseconds for 3,072 records each:

| Block policy | Stock first | Copy | Borrow | Stock last |
|---|---:|---:|---:|---:|
| Natural (1,400 fixed) | 51.38 | 48.93 | 49.30 | 50.78 |
| Forced fixed | 49.26 | 45.86 | 45.58 | 50.16 |
| Forced dynamic | 50.45 | 51.63 | 51.33 | 54.87 |

All matched outputs and byte totals, with zero allocations
in the warm timed loop. The fixed-only arm favored reuse;
the variable dynamic control is not a credible speed claim.
The similar copy/borrow prices do not justify choosing a
more invasive arm. [MA3349](../ma3349/PLAN.md) prices the
actual independent pack encoder on two real-file families.
