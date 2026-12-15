# MA3802: hold oversized speculative prefix clipping

Real local S3 range client, exact payload bytes and clean background
drain in all 15 ordinary and 15 race cases. With a manually small
2 MiB page cache, a demand for only the initial page used 16 KiB in
stock, 1 MiB with full prefix and 256 KiB with quarter-prefix clipping.
The late-sparse case used 48 KiB stock, 1,072 KiB with full prefix, and
304 KiB with the quarter prefix. Zero *demand* GETs was not lower cost;
there were still 3 origin requests in the quarter-prefix case. Ordinary
fitting plans kept the same origin bytes and GETs. On a truly wide read
both clips fetched the same 2 MiB as stock across two rather than one GET.

This probe uses the signed client with a controlled origin that does not
validate SigV4 and no network latency claim. Hold both prefix variants.
MA3830 prices a disjoint follow-up: skip all oversized prefix bytes and
optionally consider whole later spans, with wrong-prediction holdouts.
