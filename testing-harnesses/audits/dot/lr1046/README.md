# LR1046: projection and ownership are different optimizations

[Selective Late Materialization, VLDB 2025](https://www.vldb.org/pvldb/vol18/p4616-liu.pdf)
shows why the benefit of materializing attributes depends on the
stage and costs paid by the other paths. [Dual-Density, PVLDB
2026](https://www.vldb.org/pvldb/vol20/p748-laspias.pdf) illustrates
a different but useful distinction: logical shrinkage does not
reclaim allocated pages if the backing geometry remains fixed.
Neither paper evaluates S3 replication. The direct transfer is
separating what must survive the first phase from what must be
owned independently after it, not carrying over either speedup.

The model exhausts 131,071 masks through 16 rows for stable
exact partition. For 160,000 full Go rows and 1% authority,
a shared arena can retain 11.52 MB of backing-array payload
during the authority tail; independent exact arrays only 0.115 MB.
The transient membership bitmap costs 20 KB. Compact key+size
rows change those payload lower bounds to 3.84 MB and 0.038 MB.
These figures omit strings, allocator overhead, HTTP buffers and
GC liveness; original input may still be retained for fallback.
Do not claim net heap savings without native lifetimes measured.
MA4334 prices allocation/correctness and MA4338 isolates projection.
