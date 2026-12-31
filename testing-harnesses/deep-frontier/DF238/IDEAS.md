# DF238 ideas beyond the mission
- Member-level units for changed tars: key each tar member by its header and data digest, so a changed release keeps unchanged
  members in place instead of naming them again (B warm tar still walks 168 MB of chunk rows).
- Retention over many trees: one pass that computes the holds of all trees at once (lifecycle, maintenance) instead of one scan
  per tree; or an index of forks kept beside the roots.
- Derived Parquet or JSON projections as further operators, versioned like unpack, once a consumer needs them.
