# MA1172: reuse COVER trainer buffers at identical dictionary geometry

**Decision: qualify the clean bounded multi-batch candidate.** All 24
native arms produced exactly identical replacement pack IDs, including
the 131 preset-coded curl records and its mirrored context. All 192
signed responses and each deep verification passed. The exercise changes
neither the hash table geometry nor training/tie-break order.

| Native small-file workload | Trainer invocations | Paired allocated-byte ratio | Paired CPU range |
|---|---:|---:|---:|
| 1,260 real curl files | 22 | 0.331× | 0.854–3.267× |
| nginx + zlib small files | 2 | 0.698× | 0.906–0.974× |
| Incompressible size-matched curl files | 22 | 0.330× | 0.398–0.994× |

The curl lane allocated about 133.2→44.1 MB. Work owns only roughly
4.27–4.28 MB of scratch during the operation, size based on the largest
sample, not per pack and not after the maintenance compressor is dropped.
CPU does not qualify as a general improvement. The no-use random
and mixed cases still perform training; this change does not alter
the decision. Clean normal/race qualification is separate, and no
default context size or format change is implied.
