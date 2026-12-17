# MA4606: signed repair proof ranges, cohort and scatter

On the pinned DF119/120 engine, eight helpers served twelve independently
authenticated output blocks. Both ordinary and race recorded the same
intervals, signed request counts, transferred bytes and exact outputs.

| Layout | Request strategy | Helper GETs | Fetched bytes |
|---|---|---:|---:|
| Cohort | Independent | 96 | 1,310,208 |
| Cohort | Touching only | 24 | 1,310,208 |
| Cohort | Bridge two 16-byte gaps | 8 | 1,310,464 |
| Scatter | Independent, touching, 16 KiB or 64 KiB gap | 96 | 1,309,184 |

The 256 additional bytes are across all eight helpers. Bridged bytes do
not appear in returned outputs. The scatter control demonstrates that
neither touching nor loose gap limits imply a request reduction. This
is a signed loopback prototype, not a persistent repair patch, a WAN
latency claim, or a recommendation to enable any serving policy.
