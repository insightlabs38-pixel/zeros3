# MA1101: direct compact parser preserves producer-explicit layouts

A real Arrow uncompressed wide fixture was archived. The lab recipe records the exact original run headers and padding instead of using the standard predictor on 157 default definition pages and 157 dictionary-value pages. These are valid equivalent recipe records, not a changed Parquet file.

The full and direct-compact metadata parsers matched every typed segment field after selective expansion. Sixteen native 4 KiB ranges plus complete reconstructed bytes matched the input, normally and under race. The raw log's “sidecars” counter is the total parsed segment slots, not the count of allocated explicit sidecars.
