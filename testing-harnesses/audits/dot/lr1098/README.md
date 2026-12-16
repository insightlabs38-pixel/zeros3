# LR1098: sealed base plus append-tail has a real read-cost tradeoff
Use an actual immutable Vortex base and a separately written 256-row Vortex tail. Their concatenation is Arrow-equal to the monolithic appended file. Preserve the whole old object without changing writer defaults: current base+tail file bytes are 1,868,456 vs a 1,877,348-byte monolith. This is file size only, not physical retained occupancy.

| Exact projection | Monolith HTTP bytes | Base + tail HTTP bytes |
|---|---:|---:|
| One column | 79,555 | 144,734 |
| Six spread columns | 1,567,267 | 1,596,486 |
| Six adjacent columns | 150,507 | 214,214 |
| Sixteen spread columns | 1,763,603 | 1,787,894 |
| All 128 columns | 1,861,777 | 1,876,494 |

All exact projected Arrow tables match. Each uses 3 HTTP requests for the monolith and 6 for two separate readers, including HEAD calls. These observed local HTTP results do not measure parallelism, client caching, object billing or query latency. Test physical ZeroS3 retention separately while preserving the extra read cost; don't recommend expanding into arbitrarily tiny tails.
