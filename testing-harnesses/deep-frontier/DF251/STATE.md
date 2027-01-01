# DF251 state

- Status: **ACTIVE**. Integrator and publisher of DF248-DF251.
- Owner token: df251-7ff649f71fdb. Lease claimed 2027-01-01T07:01:59Z, expires 2027-01-01T10:01:59Z.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF247: COMPLETE, released. No recovery needed.

## Seam, proposed by the integrator (names conceptual; each owner decides its own inside, and says in its STATE where it differs)
- **Source** (DF248): a typed record collection (16zz6) whose schema has a vector field: dtype and dimension are the field's type, values are
  finite, bytes canonical little-endian. Metadata and vector are one row under one root, so there is no second commit. The metric belongs to
  the question and to an index's definition, not to the bytes.
- **Row ID**: the row's primary key tuple (16zz6 bytes, `TypedRow.Tuple()`); stable over generations. Ordinals exist only inside one derived index.
- **Source commitment**: what DF245 binds to: (collection ID, generation, commitment, contents digest). Equal contents answer, nothing else does.
- **Exact stream**: for one generation and field, rows in key order: (tuple, vector), in batches; fields that are null or missing have no distance
  and are never in an answer. Distances are float64 results of one defined summation, so that two builds agree bit for bit; ties by tuple.
- **Candidate**: (tuple, distance, kind exact|estimated); a set of them says its source binding, whether it is complete (every row that the
  filter lets through was considered) and how many were looked at. Only exact distances are shown; an approximate answer reranks.
- **Index** (DF249): a derived record collection, as 16zz7: definition with hash, state (binding, ready|partial), note that says what it is and refuses
  ordinary batches, build and refresh as one resumable path over `idxDiff`. It needs: create, refresh, open-for(source root) -> search(query, k, effort,
  filter) -> candidates with completeness.
- **Filter** (DF250): the predicate is 16zz9's `QueryExpr`; what comes out is a set of tuples or a test of one tuple, with an estimate of how many.
- **Sections** (to keep merges apart): DF248 16zz10, DF249 16zz11, DF250 16zz12, DF251 16zz13 (each after 16zz9, before 17). Commands: DF251 takes
  `zeros3 vectors` (ingest, query, index status/build/rebuild/drop, fixtures); others hang theirs under `typed`/`records` or a name of their own.
- DF251 works until then on a local adapter: a `binary` field with little-endian float32, exact scan.
