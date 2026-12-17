# MA4938: the shared root reader preserves its existing callback

Independently encoded dictionary rows with UTC/non-UTC time, canonical and inline identities, and widths 1/24/1,536. The existing nonnil consumer saw the same UUID/digest sequence and the totals matched, normally and under race. Callback allocations were identical in all fixture sizes. For 1,536 entries the ordinary callback median was 5.138→5.166 ms and race 83.838→81.097 ms; the ordinary 24-entry median was 1.328→1.426 ms. Paired timings did not establish a callback speedup.

This is a parser-consumer guard, not an open, recovery or authority throughput guarantee. The callback-free totals lane was lower-cost at 1,536. The existing no-op callback used to validate folded pages is a separate prerequisite ([MA4942](../ma4942/PLAN.md)); it may expose overhead that a real checksum consumer hides.
