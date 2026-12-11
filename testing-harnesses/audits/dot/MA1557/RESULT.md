# MA1557: coalesce whole-object bundle prefetch without new gap pages

**Qualified standalone** on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`. Apply
`remote-whole-bundle-prefetch-df7172.patch` with zero fuzz.

For full-object reads only, combine different pack members of one
verified remote object. Each member's existing ranges and allowed
gap merge run first; combine the resulting page union without
introducing cross-member gap pages. An unaffordable combined plan
falls back to the same separate admission. Dynamic cache/queue
state may still affect what is fetched. No range-only behavior,
payload verification, pack ownership, or stored format change.

[MA1554](../MA1554/RESULT.md) recorded 35→15–17 GETs in three
whole-object pairs for unchanged 18,999,988 bytes. Clean normal and
race used 21 and 16 GETs on that bundled whole trace, same bytes;
partial controls stayed at 22 GETs and 6,593,590 B with a 64 MiB
cache. The 1 MiB pressure control stayed exact and cache-bounded.
No latency win claimed from loopback.

Six normal and five race tests, 76 exact signed responses each
(including bundled whole/mixed and reopened single/bundled/
multipart range controls); recall/collect, raw/blocked spans,
source seal and Linux amd64/arm64 passed.
