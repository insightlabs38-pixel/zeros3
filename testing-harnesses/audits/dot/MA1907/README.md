# MA1907: Qualified exact multichain similarity sketch

**EFFECTIVE** on the measured DF79 stage and reader. Builds on the
[MA47](../MA47/) contiguous-window observation. Within each read block,
four independent scalar recurrences enumerate the same complete
windows; the existing bottom-k result is exact. A cutoff avoids
offering values that cannot change a full result set. The original
partial-read boundary and final recurrence state are retained.

[MA1903](../MA1903/) CPU 10.71→5.76 ms per 2 MiB authenticated scan.
[MA1904](../MA1904/) complete native index stage 23.39→15.14 ms CPU for
320 small objects and 72.33→39.58 ms for 10 wider ones. All catalogs and
runs were byte-exact at a common generation. [MA1908](../MA1908/) held
the result on an independent SSA corpus against two chains. These are
Go scalar loops, not SIMD dependencies or a new feature encoding.

Six focused tests and five race checks pass (including native
publication, indexed-candidate scope, prior-generation discovery and
partial input boundaries). Both Linux targets built. Zero-fuzz source
reconstruction and producer sums verified on exact DF79.
