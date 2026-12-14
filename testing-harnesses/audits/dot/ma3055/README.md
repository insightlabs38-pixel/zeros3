# MA3055 · Reproduce and fix the DF94 inventory test's scheduling dependency

[Apply this test-only patch](bounded-concurrent-inventory-test.patch)
on DF94-close. It seeds loose orphans before scheduled maintenance,
bounds each writer to 48 PUTs, and forces an additional publication
just after maintenance captures its mark. The original walk and
reclaim assertions remain. The added object is checked byte for byte.

With four processes on two CPUs, stock failed 31/32 times, always
on no reclaim. The new fixture passed 32/32, then 12/12 ordinary
and 12/12 race repeats. The production source blob did not change.
The earlier unbounded one-CPU stress was inconclusive, not counted
here. No full fast-suite rerun claimed.
