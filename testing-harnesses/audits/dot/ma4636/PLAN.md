# MA4636: one JSON marshal for a canonical sealed registry

Test only the typed registry writer. Marshal a 64-digit inert slot, prove
the expected exact suffix, hash precisely the same bytes as the existing
empty-digest canonical JSON, and fill the slot in place. Fall back to
the existing sealer if a schema change makes the suffix different.
Keep stock validation, reader, reader limits and checksum semantics.
Compare final byte identity, receiver digest, stock old-reader roundtrip,
escaping and invalid registry controls. No production change yet.
