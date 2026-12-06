# MA205: Remove repeated plan-cache identity and codec overhead

Start from the MA204 verified DF45 combined source, not DF44. The seed
path currently hashes all 256 byte identities even when most use the same
executable or producer digest. Independently measure pooling native
BestSpeed writer / flate reader state, retaining no input, output,
or partially failed state beyond each operation. Verify every key byte
under trusted, untrusted and forced executable identity, and compare disk
entry bytes, compressed payloads, old-reader compatibility, native
optimizer graphs, warm cache and affected error/race tests. Regenerate
producer identity only in scratch if the official guard requires it.
