# MA4748 complete: exact bounded range replay over an offloaded pack

Real source record offsets after expiry, with a signed object-store
endpoint. Every selected raw record header and payload digest was
rechecked. Ordinary and race rows matched in all 24 cells. Each
group fetch was capped at 128 KiB. For up to eight records, an
independent cut-mask enumeration verified the optimal plans.
Price is a modeled equivalent number of bytes per GET, not a bill.

| Survivors | Geometry | Price per GET | Bytes / GETs |
|---|---|---:|---:|
| 8 | contiguous | 4–64 KiB | 49,280 / 1 |
| 8 | spread | 0–16 KiB | 49,280 / 8 |
| 8 | spread | 64 KiB | 160,160 / 2 |
| 24 | contiguous | 4–64 KiB | 147,840 / 2 |
| 24 | spread | 4 KiB | 147,840 / 8 |
| 24 | spread | 16–64 KiB | 184,800 / 2 |

Unlike the global cache experiment, adjacent exact ranges can cut
both requests and source bytes versus default caching for the
contiguous fixtures. The spread controls trade one resource for the
other. This experiment reads only; it does not stage or publish a
replacement, simulate foreground pressure or infer tail latency.
See [LR1154](../lr1154/README.md) for boundaries and follow-up.
