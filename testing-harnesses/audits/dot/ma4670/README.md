# MA4670 complete: exact inventory path and formatting portfolio

Standalone one-stamp DF119/120 patch for `4b7e0994261e6f816ebd23e873824d4ab6fb2f01`.
It turns the three [MA4656](../ma4656/README.md) controls into one patch:
component grammar without a split, component ordering without rescanning
prefixes, and reusable output bytes in canonical inventory serialization.
Do not stack this producer stamp on another standalone patch.

Nine targeted engine groups passed ordinary and race, including capture,
linked-restore repair, ordinary restore resume, authenticated remote proof,
malformed artifact and process-cut coverage. Both Linux builds and exact
forward/inverse patch comparisons passed. Isolated benchmark receipts live
under MA4656; deeper replacement is not a claim about whole-store timing.
