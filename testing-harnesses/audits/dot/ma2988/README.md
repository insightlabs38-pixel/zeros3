# MA2988 · Singleton tags save 2% allocation after ordinals; hold

The anchor is the compact ordinal roster, not original DF93.
An exact per-manifest tag inlines zero/single hits and references
a worker-private spill for multi-hit sets. No manifest read or
digest verification is removed. All 72 signed query responses
and the existing varied-layout/damage/concurrency oracle match.

Cumulative allocation fell approximately 2% in all 24 paired
cells. In the rare 8,192-root lane CPU rose 13.5% and elapsed
11.1% (neither lower in any pair), with A/A also above stock
by 7.7% CPU and 8.1% wall. In the large shared lane, CPU was
about 6% lower, indistinguishable from the A/A movement.
Keep the ordinal implementation and preserve tags experimentally;
do not trade this little space for uncertain CPU and extra
working-state complexity.
