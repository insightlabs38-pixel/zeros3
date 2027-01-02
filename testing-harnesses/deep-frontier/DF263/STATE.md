# DF263 state

- Status: ACTIVE. Integrator, publisher and sole final qualifier of DF260-DF263.
- Owner token: df263-02ea70d5fb02. Lease claimed 2027-01-01T23:03:43Z, renewed, expires 2027-01-02T03:09:19Z.
- Baseline pin: research/next 9f0f38aced86379b42679a17ed013d0561de3b79 (DF256_COMPLETE DF257_COMPLETE DF258_COMPLETE DF259_COMPLETE
  DF256_DF257_DF258_DF259_INTEGRATED at 828e73ff, all leases released), engine blob d73fae9053e9de0fa35dbe0f09625b228c1411e1.
  Gates there (DF259 raw/gate.txt): fast first FAIL on 14ff6f92 (fixture of TestDF229Interrupted), repaired; fast PASS 245 s and authority PASS 1312 s on 9f60d09c; later commits change reports only.
- Predecessor slot DF259: DF259_COMPLETE, released. No recovery needed.

## Selected scope (section 16zz25; 16zz22-16zz24 are left to DF260-DF262)
1. Graph patterns in the SQL of 16zz21 (`GRAPH_TABLE`, a part of SQL/PGQ): joins for fixed edges, one operator ("hop") for quantified ones, paths as witnesses by step; over declared graphs of collections and tables, and DF260's.
2. Lookups driven by the small side of a join (any SQL query).
3. Merge of graphs by element and property, forks with ID ranges of their own, archives with only those indexes that answer, GraphML, graphs made of collections.
4. Seams of the group: DF261's indexes over DF260's graphs, both behind patterns and behind DF262's TraverseSource.

## Progress (resumable)
- gt.go, gt2.go, zeros3_df263_test.go here: what stands on the pin. Everything that needs the peers is a patch on a local trial merge of their heads, kept as code/trial.patch.gz (made by `git diff` against that merge; code/merge.py
  merges zeros3.go section by section). At integration gt*.go become section 16zz25 of zeros3.go.
- Done: patterns against a model (5 ways each) and DuckDB/DuckPGQ on Debian's graph (code/judge.py), merge, build, GraphML (NetworkX, igraph), archive, adjacency and traversal seams.
- Next: workflow in one transaction, HTTP, owners, command, refusals, defects, lab; then the peers' READY heads, source map, producer sums, costs, fast, authority, publication.
