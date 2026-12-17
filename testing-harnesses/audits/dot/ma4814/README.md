# MA4814: buffered compact inventory beats the streaming tradeoff

Same synthetic server-shape files as MA4812, no real network or
production change. The ordinary decode keeps the exact response
buffer and type-checks discarded strings without retaining them.
The fallback reuses those exact bytes; stock typed error,
duplicate/unknown fields, null, late faults and ordered keys
matched in both lanes. 24 rotated samples per lane.

At 150,000 rows / 42.15 MB buffered JSON, ordinary known-length
stock allocated 135.03 MB versus 77.27 MB compact, and retained
28.60 versus 9.10 MB after GC. Median decode was 174–197 ms
stock versus 157 ms compact: 3/4 wins against both ordinary
controls at this size, 4/4 at 40,000. Race allocated 144.63→86.87
MB wide, with less retained heap but mixed elapsed. This avoids
the consistent slowdown of MA4812's per-row streaming decoder
on this fixture. It is not a claim about real signed restore
memory or throughput. MA4816 tests the real owner client next.
