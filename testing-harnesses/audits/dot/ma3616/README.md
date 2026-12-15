# MA3616: streaming the same prune frames alone did not help
Frame visitor kept stock JSON payload bytes, grouping,
error order, and exact ordered SHA-256 frame hashes normal
and race. Production apply is unchanged. 240,000 rows
produced 37 frames for one key and 48 across many keys.

Sampled heap at the emission boundary stayed about
68.4 MB in both one-key arms and 77.7 MB in both many-key
arms. Cumulative allocation and elapsed were mixed;
streaming without reusing scratch did not demonstrate a
memory improvement. These are boundary samples, not
full-process peaks. Hold from production. MA3626 tests
reusable output and row arenas separately against stock.
