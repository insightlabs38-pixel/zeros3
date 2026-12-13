# MA2659: measure a source-identity-first warm rerun

Use actual signed CMake objects with independent metadata.
Capture the ordinary full-source read, then compare
an exact optional chunk count from the projected source.
Fetch full source records only for nonmatching identities.
Compare all unchanged, 25% changed, all changed, and
a deliberately changed source publication between reads.

The test-only planner never sends a write. A healthy
all-unchanged control is compared with the real signed
idempotent rerun's chunk/size counters. No speculative
second full read is trusted unless it matches the earlier
source publication and chunk count. This prices a future
opt-in path, not a change to normal replication flow.

Both focused and race groups passed, including known
zero vs absent count. On 20 unchanged files, the exact
source read shrank 352,955→9,335 bytes with one request
and the same 3,700 reused chunks as a real no-write rerun.
Five changed files needed two requests, 97,588 bytes.
All changed needed two requests and more bytes (362,290).
The controlled later source publication was rejected
rather than substituted into the previous observation.
