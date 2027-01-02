# DF263 state

- Status: **DF263_COMPLETE**. DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE DF260_DF261_DF262_DF263_INTEGRATED. Integrator, publisher and sole final qualifier of DF260-DF263.
- Owner token: df263-ccb2b8181b77 (recovery by DF267's session). Lease claimed 2027-01-02T03:52:55Z, RELEASED 2027-01-02T04:27:52Z with this commit; no renewal follows.
- Recovery: df263-02ea70d5fb02 stopped at a usage limit; its last commit is b7f22d93 (01:21Z), its lease ran to 03:55Z. Taken over before that on the repository owner's direct word, given in the session.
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
- Integrated by one merge commit: DF260_READY c03a797c, DF261_READY 04b358f7, DF262_READY 95a668da; all on the pin, released, identities checked. gt*.go are section 16zz25 of zeros3.go now.
- Done there: source map, producer sums. Judges and lab were run on the trial merge of the same sources.
- Done by the recovery: targeted tests in both modes, race, defects (42 of 42), judge, costs of the 58 new tests, report. Engine blob 0aea3e26, as b7f22d93 left it. Candidate frozen with this commit.
- Gates: fast (after a repair of the clone, not of the tree) and authority PASS on fe85335d; raw/gate.txt.
- Published to research/next by a fast-forward from 9f0f38ac. Nothing is pending. The next group is not started here.
