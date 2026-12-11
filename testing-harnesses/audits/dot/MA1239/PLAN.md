# MA1239: offload only needs the live-manifest pack set

Following the remote offload path beyond its root observer, the
incumbent constructs hex liveness maps, converts them back to digest
tables, then computes full usage counters only to keep packs with live
manifest records. Separate two candidates: retain full usage counters
against the existing binary result, then instead project exactly the
live manifest primary locations. Keep the same post-walk pack
snapshot, exclusions for open/gone/dictionary records, incumbent
primary preference, scope observation, and readback proofs. Compare
exact exclusion maps and complete reported dry plans, with mixed
inline/external, aliased and archived roots, snapshot and multipart
controls. Do not change metadata placement or eligibility policy.
