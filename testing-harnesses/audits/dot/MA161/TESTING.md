# MA161 qualification

- Nine targeted native tests passed: MA161CountRuns, MA159ProofOrder,
  MA159WideHistoryFallback, NamespaceGenerationAgainstModel,
  NamespaceGenerationDamage, NamespaceGenerationHashChain,
  OrdinaryOpenUsesNamespaceCheckpoint,
  NamespaceCheckpointMatchesHistoryMultipartAndTail, FB01ConflictingCheckpoint.
- Five of these passed again under race: MA161CountRuns, MA159ProofOrder,
  NamespaceGenerationAgainstModel, NamespaceGenerationDamage and
  FB01ConflictingCheckpoint. Standalone vet, build and exact patch reapply passed.
- Twenty whole proofs per cohort at each P2/P4 and 48 real paired warm
  opens. No full-suite, power-loss, cold-drive or persistent format claim.
