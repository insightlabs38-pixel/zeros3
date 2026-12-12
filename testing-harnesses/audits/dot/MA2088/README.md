# MA2088: parse and hash authority piece lists independently
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Valid
native-marshalled authority records from 1 to 16,384 piece references;
vary canonical size encodings. Compare bounded piece-slice reservation
and exact batching of the existing program-key hash. For every mode
the decoded fields and SHA-256 program identity match stock.

- Reserved slice lowered parser allocated bytes to 0.585 at 16 pieces
  and 0.482 at 256, but the fixed prefix reserve followed by growth
  increased allocation to 1.058 at 4,096. Only reserve lists that actually
  fit the bound rather than using that bound as a prefix on wider ones.
- Batching had no useful tiny-list result; median identity CPU was
  0.912/0.852/0.868 at 256/4,096/16,384. No byte or compatibility change.
- The two variants share an explicit remaining-length defensive check
  before consuming each piece digest. Timings are parser/hash-only,
  not signed throughput. Follow up on gate-selected variants in the
  native reader, keeping small-list behavior unchanged.
