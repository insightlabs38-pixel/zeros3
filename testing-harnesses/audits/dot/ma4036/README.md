# MA4036: clean direct first managed spool run

The standalone patch writes sorted records directly from the
first resident payload, instead of passing those bytes through
the scratch file. Later run generation, comparator, format,
memory gate and destination are unchanged.

Normal and race cover no spill, all-zero, 50,000 duplicate-key
records and wide records. The real 7.07 MB Roslyn assembly
emitted the same recipe and all 2,472 component byte strings at
32 MiB and 1 MiB staging budgets. Independent DEX/CLR native
lifecycle passed at the normal and forced-spill settings.
Both Linux builds, one producer stamp and inverse were checked.

Use [MA4006](../ma4006/RESULTS.md) for process I/O observations,
not a claim of device traffic or wall-clock gains. This is
independent of the after-spill index trim and packed-run file.
