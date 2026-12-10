# MA1092: variable-length group scans on top of fixed-width replay

Validate each byte-array length in its already-loaded group, then append the complete contiguous span once. Separate candidate reserves known offsets capacity. A six-group-geometry canonical matrix verified all record lengths, offsets, decoded bytes and cursor counts before native comparison; regular and race native ranges and whole outputs matched.

Group transfer alone saved 4.3% whole wide-plain and 3.7% whole wide-Snappy allocation while copying 1.82 MB of canonical text spans; adding reserve saved 4.9% and 4.2%. Whole CPU did not consistently improve. On wide plain 4 KiB the bulk-only CPU ratios were 2.00/1.59/1.63 despite much smaller copied spans, while the wide Snappy and LZ4 short controls were mixed. Hold the unconditional path. Test a whole-only path separately if replay allocation becomes the target; do not add it to the already-qualified range stack.
