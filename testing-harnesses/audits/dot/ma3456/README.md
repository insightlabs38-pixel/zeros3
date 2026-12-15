# MA3456: reuse decoded buffers across verified compressed bodies
Exact ZeroS3 DF104/105-close source and loopback signed transport. The
wire-scratch arm was identical across all three runs; measured
differences come from decoded-buffer reuse. Five streams per receipt:
8 members averaged by median batch 2.56 MB fresh vs 0.83 MB lazy vs
0.59 MB exact reservation; 64 members 20.00 MB vs 1.69 MB vs
1.32 MB. Both reuse treatments improved cumulative allocations in
every pair; timing mixed across the larger sets.
Normal and race each exercised 50 distinct cold DEFLATE members
through repeated real CAS flushes, signed malformed frames and
verified-prefix retention. Every member stayed exact. No raw
benefit is claimed. Prefer qualifying lazy first: maximum-size
reservation has not been priced on short streams or active peers
that fail midstream, and this result is not a peak heap measurement.
