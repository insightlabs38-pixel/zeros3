# MA172: per-operation scratch for exact thin base reads

Take the lower-risk LR109 variant: use one bounded handle/scratch
workspace at each serial verification/import site, without changing
CAS copy ranking, cryptographic validation, virtual fallback, errors
or observed length. Do not materialize retained base data or alter
the archive. Verify actual read-only and import paths end to end
against loose, packed raw, DEFLATE, blocked, virtual and mixed copies.
