# MA2578: rule out the obvious authority closure spool shortcut

Read-only on the official 3031590e6 close (engine 537af41e).
`handleAuthorityExport` plans the exact wire size and sets
Content-Length before sending every successful native response.
`tryReplicateAuthority` already keeps declared-small closures
in a size-bounded buffer, hashes the header and payload for SigV4,
and spools larger or unknown lengths to disk before the signed
destination import. A hybrid unknown-length spool would not
activate on the normal native peer. Do not add that branch or
promise wire/storage gains without an observed unknown-length
peer whose closures justify the compatibility change.

The more credible sequential-RTT opportunities are repeated
destination authority descriptor requests and stable explicit
base hints across one command. Those hints are advisory and
cannot replace destination commit conditions or dependency
proofs. Any follow-up needs real reuse counts, expiry/changed-base
controls, and compressed/authoritative byte accounting before
proposing wider transfer changes. This is source analysis, not a
new benchmark or a change to authority behavior.
