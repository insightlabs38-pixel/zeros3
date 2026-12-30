# DuckDB original catalog schema and table pointer prefix

Original v1.5/v2.0 checkpoint fixtures from 4717. Parse the current checksummed metadata slot chain by explicit serializer property IDs, nested object grammar, and exact logical type information, preserving native table pointers and index-allocation descriptors. Compare decoded column names and nested logical types against independent DuckDB 2.0.1 read-only SQL catalog queries. Physical total rows and visible SQL row counts are intentionally separate. The first unsupported top-level ART index entry is reported, not skipped; this is not a complete native catalog, table row-group traversal, or database query implementation.

Sources: pinned DuckDB v2.0.1 storage/checkpoint manager and serializer implementation (hash manifest in out/upstream.json); reproduce with the original restored 4717 fixture path as argument to reference.py in the campaign workspace. Native parser qualification not yet attempted.
