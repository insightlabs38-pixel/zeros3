# DF251: vector collections in an application: loads, life of indexes, what an answer may miss (section 16zz13, `zeros3 vectors`); integration of DF248-DF251

Integrator and publisher of DF248 (vector fields, 16zz10), DF249 (vector indexes, 16zz11), DF250 (nearest rows by predicate, 16zz12); details in their reports.
Pin research/next 9df15d57 (DF244-DF247). Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. Read: Faiss wiki, HNSW, ACORN, 16zz4-16zz9, 16zx, 16zj*. Nothing ported.

## Gap and choice
The peers give a field, a graph and a predicate. An application has files of millions of rows, a collection in use, an index that lags, and a number it can understand: how many of the true
neighbours it gets. Compared for loads: a generation per batch (readers see halves, as `typed load`); one batch (256 MiB at most); **a stage, a private fork that one
transaction publishes**. For accuracy: an effort as Faiss and pgvector have it (says nothing of the data); **a recall, measured on the collection**.

## What was built
- **Loads**: rows (CSV, JSON lines) with vectors (.npy, .fvecs, .bvecs, .npz) as put, insert, update or whole replacement: one generation whatever the size. Every part is durable, the same
  command goes on after an interruption, a part sent twice counts once. If the head moved the load is merged by row, or refused with the conflict; a replacement is refused.
  A named index (`-index`, or `all`) is brought to the stage first, so it answers from the generation's first moment.
- **Queries**: many questions, vectors or keys of rows, an expression, chosen fields; rows fetched once in key order. `mode`: exact, approx, or auto. `against N`: what another generation
  answers otherwise (came, went, moved). The answer says generation, mode, `complete`, and why an index was not used. Without an index that answers for exactly these contents: exact.
- **Recall, not effort**: building an index measures it against true answers (200 rows as questions, or the application's own) and keeps the table with it. A query names a recall; the least effort
  whose mean less two standard errors reaches it is taken. Auto then asks 4 times as wide until the answer stays, and the rows when that is as dear.
- **Life**: index-build, -status (which generations it answers for), -refresh, -measure, -check, -drop. What was measured of an earlier build says nothing. Archives carry all of it.

## Integration
- 16zz11 reads and measures `vector(..)` fields by 16zz10 (float64 too; `binary` still works); 16zz12 measures by 16zz10 and walks 16zz11; `records nearest` and `vectors query` share that route.
  Questions of one request share the rows that their expression selects. One definition of distance (DF248's), three sections equal to it bit for bit (TestDF251Course).
- **Found by it**: an index that had been brought to a stage named the stage as its source in its note, and no list showed it until the next refresh; after a crash, never. Whose index it is
  says its definition now. My split of 16zz12 first crashed on refused requests (a cleared cleanup); DF250's tests showed it.
- Source map 149 entries, producer sums regenerated, costs of 39 new tests added. Peers' commits are all ancestors.

## Evidence (raw/)
Real embeddings, the released command alone, numpy float64 as judge. 50,000 rows each; 20 questions of 8 kinds a set: **320 of 320 exact answers equal**, four generations, with and without expression.
| | 512 dimensions (dishes) | 768 (titles) |
|---|---|---|
| source, rows and vectors / store after the load | 116 / **114 MB** (15% of its vectors are copies) | 163 / 165 MB |
| load / replace all, 1% differs / correct 1% of vectors | 2.0 s / 1.7 s, +0 MB / 0.30 s, +28 MB | 2.0 / 1.9 s, +0 / 0.30 s, +30 MB |
| index: build with measurement, size, heap of the process | 13.9 s, 29 MB, 0.7 GB | 37 s, 46 MB, 1.0 GB |
| correct 1% with the index, again | 0.38 s | 0.45 s |

| ms a question (100 at once, 4 cores), recall at 10 | exact | auto | approx, effort 256 |
|---|---|---|---|
| dishes, questions near rows | 3.8 | **1.5, 0.999** | 1.4, 0.999 |
| dishes, between two rows | 4.4 | **2.2, 0.923** | 1.5, 0.918 |
| titles, near / between | 7.7 / 7.8 | **3.8, 0.997 / 4.0, 0.991** | 2.0, 0.991 / 2.1, 0.987 |
| half, a tenth, a hundredth of the rows selected | 1.1-4.8 | 0.5-4.5, **exact by choice** | the same |
| one question in a new process | 59-83 | 59-71 | |

- **A measured recall does not carry over to other questions**: at the effort measured as 0.99 (0.975), means of two rows find **0.76**, noise 0.29-0.41 (raw/questions.txt). Auto: 0.92-0.99 and 0.98.
- Rows out of key order: parts of 8 MiB wrote 1289 MB for 158; the client sorts them on its disk now: 2.1 s, 158 MB, the same contents.
- tests.txt: 115 tests of the group and the changed paths in both modes, race, fuzz. defects.txt: 27 planted; 2 were missed at first, a third was not seen because it hid the note's defect above; all caught now.

## Negatives and limits
- **Is the index worth being the default? Not at these sizes.** Nothing builds one unasked: at 50,000 rows it saves half the time of an exact batch, nothing in a new process, costs 14-37 s and over a quarter of the vectors' space.
  DF249 and DF250 measured 1M rows (1.4 or 6 ms against 690). In between is not measured here.
- Recognizing strange questions by the distance of what they find failed (0 of 200), and was dropped. Auto is near its promise, no guarantee: 0.92 in one set. Only exact is complete.
- With an expression no recall is promised; few selected rows are measured all. 200 questions cannot prove more than 0.985: ask for 0.99 and auto answers exactly, unless measured with more.
- Re-measuring and the two thresholds of auto (64, 4 times) were chosen on the same two sets; there is no holdout.
- A load into a merged head brings its vector indexes after it, not with it. Workspaces leave vector indexes behind (DF249). One store; no remote serving.
- Loads of more than 50,000 rows were not timed; memory is bounded by parts and sorted runs of 4 parts.
- Gates, raw/gate.txt: fast (274 s) and authority (1346 s) pass on the frozen candidate, each on its first run.
