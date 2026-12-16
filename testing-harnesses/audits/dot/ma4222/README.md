# MA4222: align to the older client's actual footer request

Use the LR1012 real 16 KiB suffix plus missing-prefix sequence.
Compare actual ZeroS3 packed representation-source bytes for two
direct requests, separately checking the same bytes through signed
ranges. Align a 16,376 byte external body frame immediately before
the inline eight-byte trailer; keep 64 KiB prefix chunks.

| Two requests, 16 KiB first | End-64 | Client-aligned tail |
|---|---:|---:|
| 192 columns, parsed cache disabled | 731,379 B | 665,827 B |
| 192 columns, parsed cache populated within pair | 466,548 B | 400,996 B |
| 768 columns, parsed cache disabled | 861,878 B | 796,422 B |
| 768 columns, parsed cache populated within pair | 553,109 B | 487,613 B |

The 8-byte-first control was flat or up to 96 B worse. Ext4 allocation
was unchanged on the smaller file; the larger added 4 KiB and one
external component. The parsed-cache control had two hits per pair;
it is not a component-cache or device benchmark. No default or format
change. [MA4230](../ma4230/PLAN.md) separately replays the newer
DuckDB overlap and the older client shapes from the captured traces.
