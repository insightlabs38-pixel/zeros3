# MA3330: Measure an early end for fully protected history rows

Even if the entire key history is protected by keep-last,
current code copies and checks the sequence order before
returning no removals. Test early zero only as a separate arm
from the sorted keep-only borrowed prefix. Test one inversion
at either end (fallback cost), tiny versus wide, both standby
and age-retention criteria, and actual native archive plans.
No shortcut when age can retire a row not protected by keep-last.
Treat measurements as experimental until complete.
