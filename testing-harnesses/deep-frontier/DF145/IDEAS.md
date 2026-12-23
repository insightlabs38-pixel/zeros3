# Beyond this assignment

- **Marks that count nodes, not rows.** The live graph could hold a count per list node and descend only when a node appears or
  disappears. An append to a 512 MiB object would then cost a mark a few nodes instead of 8,000 rows, and many versions of a long
  object one shared list. It needs a second kind of graph entry and an audit that still finds missing rows.
- **Comparing versions by their trees.** Equal nodes are equal rows, so a diff, a delta bundle or a replication plan between two
  versions can skip them and look only at the rows that differ.
- **Resumable whole-object digests elsewhere.** The recorded states would also let a replica verify an appended object from its new
  bytes only.
