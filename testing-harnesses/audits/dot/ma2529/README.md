# MA2529: does a retained reverse flight index pay for its maintenance?

The registry caps active flights at 32. A reverse index can map a digest
to a 32-bit active-flight mask, but moves work and retained state onto
registration/retirement. Compare on release-derived queries and active
rosters through one replacement plus 1/4/16/64 lookups per cycle, at
2/8/32 active flights. Both computations must report exactly the same
memberships. This is an optimistic method screen without locks, wait
duration or store costs. No new steady-state state is proposed without
evidence that actual request cadence pays for it.

Result: all memberships matched through 160 replacements per shape,
then 108 timed cases. At one lookup per replacement, the index was
slower for 2 and 8 active flights (1.43 vs 0.99 µs and 8.47 vs 7.22 µs)
and faster at 32 (20.9 vs 35.3 µs). Four lookups amortized it in these
method cases. Retained keys ranged from 48 to 4,050. No default unless
actual native replication sees the needed occupancy and query cadence;
MA2532 measures that separately.
