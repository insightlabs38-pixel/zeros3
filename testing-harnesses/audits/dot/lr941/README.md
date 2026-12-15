# LR941: CAR physical byte routing on an independent corpus

The [CARv2 specification](https://ipld.io/specs/transport/car/carv2/)
defines the CARv1 data extent and optional trailer separately. The
[DASL CAR spec](https://dasl.ing/car.html) keeps the version-1 container;
a [2026 go-car design discussion](https://github.com/ipld/go-car/issues/643)
proposes explicit span metadata for access by block. Neither establishes
a required new format for replay of an already checked ZeroS3 recipe.
The [EDBT 2026 LSM index study](https://openproceedings.org/2026/conf/edbt/paper-111.pdf)
is a useful workload qualification for search geometry, not direct CAR evidence.

Fetch exact public go-car test fixtures by immutable revision and run
geometry.py. The three 1,049-section specimens are one payload family
in v1, wrapped v2, and indexless v2. One byte fence per 64 sections would
cost 136 serialized-equivalent bytes on each. Across 1,001 byte-uniform
locators, the median linear walk was 478 headers; the fence-local walk
was 33 (max 64), excluding binary-search comparisons. The three-section
blockstore fixture is a small negative control. This independently parses
wire geometry, not ZeroS3 admission, allocations, latency or physical I/O.
No original fixtures are copied to the branch. Confirm native exact
range replay and cached/cold behavior before backing an engine change.
