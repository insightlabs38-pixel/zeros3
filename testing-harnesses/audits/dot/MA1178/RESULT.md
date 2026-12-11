# MA1178: one staging buffer per serial applied move

**Decision: qualify the isolated buffer patch.** Applied native tier
moves on clones of an unchanged source store; 16 arms, 48 exact signed
ranges and deep Verify. Source pack IDs and bytes carried matched; all
immediate exact-ID retries reported already moved. No changes to the
planner, write/verification/sync cycle or persistent layout.

In 32-pack moves (21.81 MB carried), total allocated bytes fell from
75.08–75.23 MB to 42.58–42.63 MB in all four pairs (0.567× median).
Exactly 31 fewer 1 MiB scratch allocations explain almost all delta.
Single-pack allocations were within 0.3% of stock. Process CPU favored
reuse in four large pairs, but the range was 0.106–0.825× because of
one large stock outlier; do not read it as device write throughput or a
robust fleet CPU estimate. The one-pack CPU range crossed parity.
