# MA4712: find offload's live metadata via primary digest lookup

The binary planner still sweeps every packed record to find which
packs hold a live inline manifest. Compare scanning that exact view
with looking up each verified live manifest digest at its primary
location. Keep checks for retired/open/dictionary locations; preserve
ID semantics across tiers. Use two signed real offload controls, a
cold live inline metadata witness that must stay local, and dense
hot roots. No change to packing, reachability, proof or ownership.
Do not choose a default from one fixture: sparse-manifest and
metadata-dense runs are different algorithmic regimes.

The initial fixture is not a disk-resident locator benchmark.
Direct lookup can trade a streamed primary scan for random lookups.
If the native result is promising, test persisted/dense controls
before selection; the engine's existing batched locator lookup is
a separate alternative, not assumed equivalent in cost.

The original ordinary run passed. The first race attempt hit HTTP
507 during the managed mock endpoint's conditional-create setup,
before the experiment phases. The retry keeps that ordinary receipt
and gives only the race fixture an ext4 temp directory distinct from
the Go compiler's temporary directory. Compare racing arms within
that retry; do not pool its timing with the ordinary fixture.
