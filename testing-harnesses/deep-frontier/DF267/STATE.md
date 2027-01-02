# DF267 state

- Status: ACTIVE. Integrator, publisher and sole final qualifier of DF264-DF267.
- Owner token: df267-46a12903b7cf. Lease claimed 2027-01-02T04:28:24Z, renewed 08:14Z, expires 2027-01-02T13:14Z.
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
- Integrated by merge commits (code/merge.py, section by section): DF264_READY 65326a2c, DF266_READY bcdb5c1d; released, on the pin, identities checked. Graph archives take what 16zz26, 16zz28 and 16zz29 derive.
- Waiting for DF265: ACTIVE, lease to 09:22Z, last push 06:22Z (623cd015: code frozen, its last run, report and READY outstanding). It is not this slot's to recover. A trial merge of 623cd015 in scratch had no conflict and passed DF263-DF267's tests. Then: merge, srcmap.py rows, ZEROS3_PRODUCER_UPDATE=1 on TestDF45ProducerIdentity, group tests in both modes, costs (t1run -add-costs), freeze, scripts/validate.sh fast, then authority
  (VALIDATE_LOG_DIR=/tmp/v267; the clone must not be shallow), markers, fast-forward of research/next.
