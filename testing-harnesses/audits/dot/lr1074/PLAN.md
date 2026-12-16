# LR1074: interior absent trace IDs, not trivial min/max misses
LR1070's out-of-range negative control did not need a Bloom probe. Use
16 deterministic missing IDs inside the observed arrival-order row-group
ranges and one positive guard on the new writer configuration. Verify
native parquet_metadata confirms real trace-ID filters and range
coverage. Hold dictionary limit 512 fixed within on/off arms to reduce
extraneous payload-column dictionaries and report actual metadata bytes.
No default, no public cloud or latency claim.
