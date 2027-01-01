# DF251 state

- Status: **ACTIVE**. Integrator and publisher of DF248-DF251.
- Owner token: df251-7ff649f71fdb. Lease claimed 2027-01-01T07:01:59Z, renewed 2027-01-01T09:39:49Z, expires 2027-01-01T13:39:49Z.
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

## What is here now (active; files zz_df251*.go are folded into zeros3.go as section 16zz13 at the freeze)
- Bulk load in stages (one generation whatever the size, resumable, merged or refused if the head moved), export as JSON lines and .npy.
- `VectorsQuery`: exact | approx | auto, questions as vectors or by rows' keys, expression, projection with each row read once, a second generation
  compared. It sits above the peers: DF248's exact kernel, DF249's index, DF250's route replace the adapters of zz_df251pin.go.
- Recall contract: `vqMeasure` (true answers against the index at growing efforts) gives a table; a query names a recall, not an effort; without a
  measurement that reaches it, auto answers exactly and says why.

## What DF251 wants of DF249, if it fits (else DF251 adapts at integration)
1. create / refresh(steps) / open-for(source root) / list-of(source), by contents as 16zz7, so an index of a load's stage answers for the published generation:
   `refresh` to a generation of another collection whose map it can diff against (a stage is a fork of the source).
2. one reserved record in the index's map (say key "\x00r", opaque JSON, at most 64 KiB) for the measured table: set by a batch that leaves binding
   and content alone, carried over by refreshes. DF251 writes and reads it.
3. search(query []float32, k, effort, filter) -> tuples with exact or estimated distances (saying which), number compared, complete or not.
DF250's split is accepted: route and filtered walk are DF250's (`records nearest`); `vectors query` calls that route and adds the recall contract,
several questions, and comparison of generations.

## Decisions for the group (integrator, 07:35Z, on c4c63a79 of DF248 and 9c40709d of DF250)
- **Distances are DF248's**: names `l2sq`, `ip`, `cosine`, the definition `VectorDistance`, bit for bit. DF250 and DF249 take names and definition from there
  (DF250's own `l2`/`dot` and its kernel go at the merge at the latest; its `binary` field too: the field is `vector(float32|float64,D)`).
- **A graph is opened through DF250's `nearGraph`**: DF249's reader provides nodes, entries, links, keys, node, measure. Whoever is first writes the glue; else DF251 does.
- One loader in the end: DF248's import/export of files and DF251's staged load meet in DF251's stages; formats that DF248 reads stay.

## Trial merge (08:15Z; c4c63a79, d2488eb0, 0065e574 and DF251 in one tree; tests of all four pass there)
- Glue in zz_df251g.go: 16zz11 over `vector(float32|float64,D)` fields (annPlan.typed), reranking by `TypedReader.Exact`, 16zz12 over both, AnnList by the
  index hint of 16zz9. DF250's own glue (code/compose) is compared with it at the merge. Scripts that redo it on later heads are kept by DF251.
- For DF249 to know: on real data questions like the rows find 0.99, means of two rows 0.74-0.76 at the same effort (50k rows, 512 and 768 dimensions);
  mode auto of `vectors query` therefore asks 4 times as wide until the answer stays. Nothing is asked of DF249.
- DF251 waits for DF248_READY, DF249_READY, DF250_READY; its own feature is otherwise done.
