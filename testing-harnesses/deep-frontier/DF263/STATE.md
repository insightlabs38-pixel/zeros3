# DF263 state

- Status: ACTIVE. Integrator, publisher and sole final qualifier of DF260-DF263.
- Owner token: df263-02ea70d5fb02. Lease claimed 2027-01-01T23:03:43Z, expires 2027-01-02T02:03:43Z unless renewed.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED at 828e73ff, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast first FAIL on 14ff6f92 (fixture of TestDF229Interrupted), repaired; fast PASS 245 s and authority PASS 1312 s on 9f60d09c; later commits change reports only.
- Predecessor slot DF259: DF259_COMPLETE, released. No recovery needed.

## Selected scope (section 16zz25; 16zz22-16zz24 are left to DF260-DF262)
1. Graph patterns in the SQL of 16zz21: `GRAPH_TABLE (g MATCH .. COLUMNS (..))`, a part of SQL/PGQ that refuses by name what it does not know. Fixed edges are joins of 16zz19;
   quantified edges one operator ("hop") over an adjacency seam; paths are witnesses (`ONE ROW PER STEP`) that join to typed collections. One cut pins graph and tables.
   A graph is declared over typed collections and tables (this section's own adapter), or is DF260's native one.
2. Exchange: GraphML and an exact archive of a graph with its identity; derived indexes go along only if they answer for the archived generation.
3. Lifecycle of a graph with its adjacency: fork, difference, restore, in transactions and captures as DF260's form allows.

## Seam wanted of the peers (any shape will do; adapters are written here)
- DF260: open a graph at a generation and hold it; labels with their typed properties; scan vertices and edges of a label; get some by ID.
- DF261: out and in edges (edge ID, other end) of a list of vertices, in the order of edge IDs, with the generation that they are of.
- DF262: whatever it exports as an operator over starts.
