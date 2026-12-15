# MA3824: sparse exception indexes without assuming monotone operands
MA3798 reduced map lookups but measured no dependable speedup. Compare
map lookup against window exclusion and an ordered local cursor using
the exact same real executable suite. Sort at parse, not per replay;
keep storage bytes and validation unchanged. Advance the cursor only
against the monotonically increasing instruction start, never the slot:
a later candidate may point to an earlier operand. Within a candidate,
scan the remaining small range and leave the global cursor unchanged.
Measure protected collisions and reference geometry independently from
timings. Keep candidates experimental until both native controls pass.
