# MA4366: immutable SQLite node member view

Independently test borrowing the read-only member roster rather than
allocating and copying every node digest on every range. Keep the
whole role scan (including unselected members), geometry checks,
and the same content-addressed node read. Verify exact bytes and
allocation scaling; repeated-node shapes are a model of descriptor
count, not a locality or service claim. Frozen DF117/118 baseline.
