# F38 ideas beyond this audit's scope

- Parquet range reads rebuild and re-compress whole pages (57% of a 4 KiB read is the snappy re-encode, 18% the
  dictionary rebuild; about 28 ms per 4 KiB on 60 MB Arrow files). Snappy fragments are independent 64 KiB blocks,
  so a per-page table of fragment output sizes (in the recipe or a derived cache) would let a range read encode
  only the fragments it touches. Needs a decoder that can position its value cursors at a fragment, which the
  current in-order page decoder cannot do safely.
- DuckDB Parquet with zstd stores pages as "zstd-explicit" (no exact zstd prediction for DuckDB's encoder), so
  about 6 MB per version is stored raw-new. Exact prediction of DuckDB's zstd settings would open that family.
- Planner read model: under the mixed profile the SST representation is offered and built (about 330 ms per
  version) but loses to object delta on read price, although the recipe cache cuts its 4 KiB reads about 3x.
  The read weights were calibrated before that cache existed and should be recalibrated with it.
- Offline compact leaves a loose set under 8 MiB (64 MiB target / 8) raw and unpacked unless PackSmall is on, so
  small stores end compact with more physical bytes than planned (d-pq-auth strong: 3.39 MB loose, 0.86 MB
  planned). A size-aware floor, or PackSmall by default when measured savings pay, would fix small stores.
- Long-range exact identity (arm L) still leaves 2-3x on the table against solid xz because literals are deflated
  per component. A per-family trained preset dictionary, or literals grouped into cohort frames with an index,
  are the next steps; both add read fan-in that the planner must price.
- Strong policy (splice representations, archive profile) beat the default on every dev family except small
  stores; a profile that admits splice representations for cold history while keeping recent versions on the
  read-fast path deserves a planner study.
