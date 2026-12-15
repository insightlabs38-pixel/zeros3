# MA3680: clean retained literal header on the reconstruction owner

MA3664 separated reusable literal metadata from a broad
piece-ordinal fast path. Promote only per-reader metadata
for already checked literal runs at least one piece wide.
Do not change piece lookup, cached piece validation, raw
routing, whole proof, or on-disk format. Test actual proven
authority records with signed mixed/repeated range and whole
responses, and the stock nested/error cases. Validate
producer identity, race and both Linux targets.
