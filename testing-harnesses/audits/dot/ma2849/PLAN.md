# MA2849: carry a descriptor signature column through actual locator publication

The isolated descriptor prefilter paid its one-time setup after
roughly 9–19 probes. Test the missing lifetime rule: reuse a side
column only when it matches the current descriptor slice, and give
each append the same single-owner sharing rule as the pack slice.
A candidate match always checks exact ID, tier and retired bit.

Test native withPack appends with actual locator rows, sibling
snapshots from the same state, real retire-map hiding and resurrection,
and replacing a descriptor without carrying a stale column. The
dense directory is a shaped in-memory stress setup; this is not
signed PUT latency, file publication cost, or a selected default.
