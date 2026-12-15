# MA3850: fallback after actual repeated structural fetch work
MA3844 shows output-size intent alone is insufficient: 128 small pieces
totaling only 16 KiB can reconstruct the same larger archive components
over and over. Retain the intent and existing-resident checks, then
price a per-base, per-request ceiling after *actual* native source
demand. Once selective work reaches one sixteenth or one quarter of
the base size, let the next read use the existing verified whole-base
fallback. No new shared budget, cache admission, or on-wire change.

Compare stock, intent+residency alone, and both ceilings on exact
single-small, dense, primed resident and scattered-small controls.
Report the memory cost of explicitly allowing a whole fallback as well
as aggregate logical demand. Do not select a default from the spray
control alone; it is synthetic and not a prevalence measure.
Do not set a fallback hint for a base above the existing materialization
size limit. Boundary and aggregate auth-context budget viability must
still be proved before any promotion beyond this controlled experiment.
