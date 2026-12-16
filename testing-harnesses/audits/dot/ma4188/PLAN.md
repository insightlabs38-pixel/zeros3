# MA4188: force external small Parquet footer records, not inline frame slices

MA4176's 16KiB cut merely moved all 61KiB into the authenticated top recipe:
FrameInline defaults to 16KiB. It saved no trailer bytes and inflated a
typed page lookup by ~61KiB in the ordinary fixtures. Test actual external
16KiB footer pieces using existing FrameComp records, alone and combined
with an exact inline 8-byte trailer. Keep all other spans and the recipe
validator unchanged. Include stock and trailer-only controls, actual signed
footer/body/16/64KiB/full/page reads, verified source demand and physical
footprint on both real wide DuckDB fixtures. No default recommendation
without seeing the difference in signed and physical paths.
