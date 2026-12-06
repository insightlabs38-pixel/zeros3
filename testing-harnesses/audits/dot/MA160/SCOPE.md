# MA160: journal-prefix witness cost after V4 one-pass proof

The remaining startup side independently hashes the journal prefix.
In current journalBlockHashes, workers allocate 1 MiB before they
receive a job, including an empty or entirely verified/reused prefix.
Short spans and an exact sealed hash continuation do not need this
allocation. Check journalCheckpointDigest legacy separately, and
measure the old explicit CRC witness contract unchanged.

Evaluate empty/fully-covered early return, worker-private
request-sized scratch, and production-sized warm prefixes/real
SharedOpen. Separately examine comparing expected block hashes
without retaining a second array (only if meaningful). Preserve
exact sealed-prefix reuse, partial hash continuation, retained
block order, complete SHA-256 proof and frame CRC. Do not cache
success across journal/namespace generations, skip validated bytes,
or alter error/refusal policy. Prior MA10/11 publication hash reuse
is distinct from this current read-side sizing.
