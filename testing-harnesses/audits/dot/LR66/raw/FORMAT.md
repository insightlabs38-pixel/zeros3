# Reading the retained sample tables

proof.tsv and screen.tsv are V2, proof3.tsv and primary.tsv are V3. Their decode elapsed columns refer to admission-side decoding only. V4 proof and paired results explicitly separate admission-side, ordinary cold and prefetch decoding, with Linux request-window CPU and test-process maximum RSS in the underlying sample row. V4 paired RSS is cumulative across the in-process modes, not an isolated cache measurement.

Rows in v2/v3-samples.tsv contain the named run followed by the corresponding served66 metric line (the V3 records append process user/system/wall seconds). Each V4 paired sample row begins with its four-cell fixture/repetition label. Code/summarize66.py, code/summarize-v4-66.py and code/paired66.py name the positional fields. A/A in the reports always executes stock. Source archive SHA and extracted bytes are distinct receipts; no published release binaries are redistributed here.

The interleaved dual-samples.tsv fields after run label are fixture group, effective policy, side, byte budget, signed requests, frame hits, evictions, CPU microseconds, p50 nanoseconds, and p95 nanoseconds. Side 0 is always stock; stock on side 1 is an A/A control. Both sides see the same exact request sequence, with the issuing order flipped every request.
