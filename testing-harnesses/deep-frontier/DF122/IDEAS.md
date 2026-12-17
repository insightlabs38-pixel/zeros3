# DF122 ideas beyond the mission
- Online maintenance and rebalance keep the triple decode (sealProof is offline only). Under the pass's own
  publication ordering a staged replacement could carry the same sealed proof, but concurrent writers can publish
  a pack of the same content id between the path check and the rename; that needs its own argument and fault cuts.
- Rebalance (dest set) checks the tier of the copy in the gate (copyAtTier); a tier-bound proof would extend the
  skip there.
- Staging is serial per batch (Amdahl): wall gains trail CPU gains. Overlapping the next batch's encode with the
  previous batch's sealed verification would move wall time, at the cost of one more staged file on disk.
