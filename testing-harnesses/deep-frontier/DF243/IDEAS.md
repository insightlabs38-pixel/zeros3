# DF243 ideas (beyond the mission)
- Record collections as participants of typed-root transactions (16zx): the records lock taken as a writer in the rootTxn order,
  the next generation staged under a temporary name and published at the decision. Then a capture's revert, apply and workspaces
  could take collections, and an index could move with the tree it describes in one decision instead of naming it by commitment.
- Records in the root transfer protocol (chunk negotiation, as trees have): a running server now gets an archived collection as
  one export file, every chunk sent; for large collections that already share most chunks with the server that sends too much.
- Catalog lines of records duplicate small values that the nodes hold too (LZMA codes both: 0.47 s of 3.5 s in the lab). A
  catalog-only mode (nodes rebuilt on import from the lines, as snapshot descriptors are) would halve a collection's metadata,
  at the price of a second canonical encoder that must agree with the native one byte for byte.
