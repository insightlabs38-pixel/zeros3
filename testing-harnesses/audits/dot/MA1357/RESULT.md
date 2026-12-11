# MA1357: a conditional LIST gain survives signed HTTP

Authorized local signed LISTs on an independent 40-pack layout.
The experiment performs the same authentication and manifest
verification. No response order changes. All full 1,000-row
XML pages matched byte-for-byte, including continuation data
and LastModified fields. Only the small-FD scattered arm grouped.

| Lane | Median before → after | Opens before → after |
|---|---:|---:|
| Configured limit 16, scattered | 4.66 → 3.33 ms | 1,000 → 40 |
| Default limit, scattered | 2.58 → 2.53 ms | 40 → 40 |
| Configured limit 16, clustered | 2.37 → 2.22 ms | 34 → 34 |

The saturated lane won 6/6 paired requests and allocated
1.57 → 1.26 MB. Controls split timing pairs evenly and
did not group. This is local HTTP after resetting the
engine/descriptor caches, not a network or cold-device claim.
Proceed to actual maintenance overlap and classifier controls.
