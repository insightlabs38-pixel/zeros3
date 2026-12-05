# LR52: Parquet metadata and exact physical lookup

**EFFECTIVE for the same-wire implementation.** Seven complete primary papers (101 pages), including June 2026 page pruning and the November 2026 cold-cache preprint. [Full analysis and citations](SOURCES.md). Tested on two unmodified NYC TLC files, 16 repository Arrow/DuckDB fixtures, and five controlled Arrow geometries. Nothing in the patch implements SQL pruning or modifies published Parquet bytes.

| Lane | Control → retained |
|---|---:|
| Indexed 1,024-column Arrow, 8,192 chunks, metadata parse | 5,726,042 → 2,769,939 B/op; 18,484 → 2,069 allocs/op |
| Matched no-index geometry | 5,611,353 → 2,655,251 B/op; 18,484 → 2,069 allocs/op |
| Exact physical span list, indexed Arrow | 1,322,768 → 335,872 B/op; 37 → 2 allocs; paired median 0.271× |
| Held-out NYC Yellow, 3,007,526 rows | 28,152 → 21,864 B/op for metadata; 10,384 → 6,624 B/op for spans |

- **Retained:** bounded capacity on wider row groups (and known parsed schema), per-footer reuse of short immutable encoding lists, and a presorted span fast path. Independent width allocation saved 2.76 MB at 1,024 columns; encoding-list reuse removed 16,381 allocations. Full footer validation, physical gap reconstruction, sort fallback and overlap refusal remain. Parse CPU on NYC was flat, and wide indexed paired median was 0.933×; the CPU benefit on wide inputs is much stronger for span construction than for Thrift decode.
- **Cold-only directory experiment:** the 8,195-entry wide directory cost 65,613 B fixed or 17,225 B with bounded checkpoint varints versus 1,029,036 B of original footer. Given known trusted digests, in-memory SHA check and validation took 59/46 µs. Warm lookup was 15 ns for an already parsed native span slice, 24 ns fixed and 231 ns packed. No production proof uses the directory. Do not trade persistent bytes and cache invalidation for that warm regression. Reserved for a cold-only, correctly bound storage experiment.
- **Suffix experiment not retained:** 64 KiB saved one request on 19/23 fixtures but overfetched on every success. NYC Yellow used 65,540 vs 6,369 total bytes; break-even at 100 MB/s is 0.592 ms/request before allocation, device, and scheduling effects. The 1 MB wide footer gained no call. The public TLC files are untouched; local trace and warm CPU are measured, remote service costs only modeled.
- **Exactness:** 23 native metadata and span receipts, 88,536 physical-boundary selections across both prototypes, damaged/truncated/wrong-identity directory refusal, and 12 signed responses/3 unchanged root recipes after reopen and deep verification. Race suite, standalone build/vet and exact zero-fuzz patch checked. Five pinned repetitions for combined CPU/allocations; isolated trials separately reported. No fleet RSS or SQL throughput claim.

[Qualified patch after MA87](patches/selected-after-ma87.patch) · [Reproduction](code/run.sh) · [Exact evidence](raw/exact.txt.gz) · [Benchmark summaries](raw/summary.tsv) · [Footprint and modeled prices](raw/price.tsv). MA88 resumes Parquet page/chunk analysis at DF40 line 125531.
