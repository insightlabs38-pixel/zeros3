# MA4994: exact protected run union on overlapping backup roots

DF123/124's merge allocates by the sum of input rows; slices.Clip limits
append capacity, not resident backing memory. Identical zero-change backup
roots can multiply all merged input rows but produce the same set. Test
duplicate immutable runs after full existing validation (only byte/row
equality, first-run Size precedence unchanged). Separately cap initial
output by a deterministic sample-based overlap hint, never by filtering
rows; fallback growth must be exact. Include disjoint, large shared prefix
with different sizes, 1/2 run aliasing, high near-overlap and mixed unique
roots. Compare stock/candidates after GC, not only cap(result), and collect
CPU/alloc physically at bounded scale. No bypass of signed manifest
validation, ownership, membership, minimum grace or deletion gates. Full
signed backup/reopen and distinct protected roots would be a later gate.
