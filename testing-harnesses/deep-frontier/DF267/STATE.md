# DF267 state

- Status: **DF267_COMPLETE**. DF264_COMPLETE DF265_COMPLETE DF266_COMPLETE DF267_COMPLETE DF264_DF265_DF266_DF267_INTEGRATED. Integrator, publisher and sole final qualifier of DF264-DF267.
- Owner token: df267-46a12903b7cf. Lease claimed 2027-01-02T04:28:24Z, RELEASED 2027-01-02T11:57:48Z with this commit; no renewal follows.
- Baseline pin: research/next df9687830115e23c66b70d36935ec02c67afbb3a (DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE DF260_DF261_DF262_DF263_INTEGRATED,
  all leases released), engine blob 0aea3e26d79dfd120d5dcc56eddc52635883f081. Gates there (DF263 raw/gate.txt): fast clean over two runs of one binary (a shallow clone failed four tests at first), authority PASS 1094 s.
- Predecessor slot DF263: recovered by this session on the owner's word, completed and published. Launched 2027-01-01 (America/New_York), within EX-2026-12-22-01.

## Selected scope (section 16zz29; 16zz26-16zz28 are left to DF264-DF266)
1. RDF 1.2 datasets (N-Quads, N-Triples; triples as terms refused) as a checked profile of DF260's graphs: a vertex is a term, an edge a quad. RDFC-1.0 canonical digests. RDF Patch: diff, apply, merge of forks.
2. Sheets: typed rows and vectors of selected vertices, bound to a graph and its generation, refreshed from differences; a vector goes with the text it was made of.
3. NEAREST, a source of 16zz21's SQL: vector candidates constrained by a pattern (AMONG), witnesses joined by key, one cut (BOUND TO).
4. Repairs found on the way: rows after one of more than 64 KiB in the sorts and groups of 16zz19 (older than this group); when a path pattern reads all edges.

## Progress (resumable)
- Own feature done: section 16zz29, tests, lab, judges, defects 44 of 44, race, fuzz, report.
- Integrated by merge commits (code/merge.py, section by section): DF264_READY 65326a2c, DF265_READY a255160e, DF266_READY bcdb5c1d; all released, on the pin, identities checked.
- Done on the combined tree: group tests in both modes, race, defects, lab and judge, source map, producer sums, costs. Engine blob 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722. Candidate frozen with this commit.
- Gates: fast and authority PASS in full on d4848e63, after two repairs of fixtures as old as the pin; raw/gate.txt.
- Published to research/next by a fast-forward from df968783. Nothing is pending. The next group is not started here.
