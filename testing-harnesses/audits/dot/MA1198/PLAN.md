# MA1198: overlapping large scans after a peer is resident

At the same native cache capacities, overlap a Pingora and curl whole
read after warming zlib. Compare stock, one-slot headroom from MA1196,
and the same split restricted to best-effort no-eviction sparse writes.
Await both transfers before each restart, check all signed bytes and
deep verification. Report peer plus original-prefix useful bytes,
active-scan eviction count and physically allocated disk. New short-cut
writes are experimental only; normal demand and filesystem reserve
checks continue to use the existing semantics.
