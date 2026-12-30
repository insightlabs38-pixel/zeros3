# New-format retained visibility holdout

Original v2.0 source with max_vacuum_tasks=0 (actual documented DuckDB setting) ensures native physical delete vectors remain, rather than comparing after vacuum reassigns row IDs. All 5,661 retained deletes and 12,339 visible original row IDs match independent SQL; confirms complete, dense bitmap, sparse-valid and sparse-invalid representations on new storage as well.
