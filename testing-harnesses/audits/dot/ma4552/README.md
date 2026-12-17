# MA4552: independently signed offload holdout for MA4546

Two actual cold packs (7,345,632 bytes fully verified at offload);
deterministic scattered 4 KiB/64 KiB ranges and complete reads from
reopened stores, signed at both endpoints. All 528 bodies were byte-exact
(66 reads per arm, two arms per binary, stock and candidate normal/race).
With zero added ahead, each binary measured 7,345,632 bytes and
110 loopback GETs; with 4 MiB ahead, identical bytes and 107 GETs.
Cache page-hit counters can differ with prefetch completion order.
This is ordinary signed coverage, not a deliberate concurrency speed
or WAN claim. The controlled overlap evidence remains MA4546.
