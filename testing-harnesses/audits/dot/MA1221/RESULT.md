# MA1221: blocked-span projection holds on signed workload value

**Hold the projected planner.** 3,456 exact signed range replies
from native DEFLATE and LZRC packs, paired at 4/16/96 KiB, half
constructed text and half release-derived SQLite source. All six
lane medians made the same number of planner calls, transfers and
GETs; 35 of 36 paired wire totals were identical. About 49, 59 and
108 projected spans were actually reached per 48-request pass, so
this is not a no-caller benchmark.

MA1214's isolated zero-allocation projection reduced signed
allocated bytes by only about 0–2.5% in the winning medians, with
some lanes worse. CPU ranges crossed parity, and blocked 16 KiB
had a 1.036× paired CPU median. Dropping planning-only table arrays
does not justify broadening the shared parser here. Preserve the
experiment, continue toward read-index representation, build and
descriptor reuse where effects are independently demonstrated.
