# MA193: compare an exact raw ledger on one descriptor
With MA192's read-back included, measure four alternatives: baseline, one
descriptor alone, streaming exact row comparisons with a digest map, and
streaming with a compact integer slot table. Keep canonical validation, full
256-bit hash equality, the existing raw payload proof and exact bytes.
Slot probes are bounded in the candidate; uncertain conditions reopen
no new file and fall back to the general validator on the same handle.
Verify native returned metadata, mismatches, proof bits, and race tests
before selecting an engine patch. Preview is not part of the chain.
