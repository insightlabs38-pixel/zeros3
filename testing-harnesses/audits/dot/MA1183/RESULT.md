# MA1183: offload dry plans do not need the legacy reachability maps

The observer's root/key ownership and tier selection are unchanged.
Against stock, exact dry-run JSON plans matched on real mixed fixtures
with 16 or 512 small native objects plus the same two cold release
archives. Two pack bodies selected per fixture. The binary planner's
applied loopback offload retained byte verification; all 12 signed
remote ranges and both deep store checks passed.

| Small objects | Paired CPU median | Paired allocated-byte median |
|---|---:|---:|
| 16 | 0.898× | 0.716× |
| 512 | 0.886× | 0.771× |

Allocation savings repeat in all four pairs. CPU ranges cross parity
in both samples. These timings are plan-only; dry runs write zero
object bytes. The apply proof is real local S3 protocol and does not
establish external latency or throughput. Qualify a small standalone
binary seam with old plan parity; no tier status or copy changes here.
