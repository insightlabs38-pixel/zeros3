# MA2999 · Remove two independent snapshot catalog allocations

On a full scan DF93 builds a root table for the caller and
rebuilds it for the immutable memo. Reuse the already validated
slice only when it is complete, retaining the original guard and
byte budget. On a warm paged catalog the verifier allocates one
page-sized buffer per memo, even if every page was already
verified during that very scan. Provision one lazy buffer per
call, never across scans or concurrent calls. Do not change any
digest checks, on-disk format, issue reporting, or memo eviction.

Test both changes isolated (cold/disabled-budget root table,
warm/shared and changing pages), legacy and paged. Use matched
rotations and report scans separately from signed requests.
Verify that a warmed memo still detects damaged page bytes.
