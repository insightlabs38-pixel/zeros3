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
