# MA3169 · Why the real pressure screen missed the candidate

On the exact Three.js slice and owner engine, all 31 optimizer targets
had long rankings, no short ones. First warm pass built 248 scalar
estimates backed by 1,684,866 program capacity slots, but **zero** first
pass locality trials. The candidate in MA3148 only compacted nonzero
locality trials in that first pass.

The second pass ran 124 locality-zero and 248 nonzero-locality trials.
The latter had 922,809 raw capacity slots before the incumbent's existing
compaction. Counts are cumulative, may overlap with aliased first pass
buffers, and do not measure peak heap. All 31 applied changes, 481,114
written bytes and reopened output matched the prior result exactly.

Do not broaden MA3148's claim. MA3174 instead tests releasing
unselected estimate programs until the second pass needs the scalar
estimates, with the same real corpus and a separate exact test gate.
