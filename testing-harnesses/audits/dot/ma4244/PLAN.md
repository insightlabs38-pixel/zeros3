# MA4244: reserve decoded padding only after its exact packed bytes validate

MA4232 attributes 80.8% of the direct parser's allocation objects to
the explicit-layout reader, not the page-header constructor. Factor a
bounded, eager reserve of just validated pad values (2–4096 entries)
against MA4216's separately authenticated single-parse baseline.
No encoding changes, no retaining entire recipes in new caches, and no
unbounded eager reserve even after a declared pad length fits. Larger
padding, zero and singleton remain the existing append path.

Compare both exact wide DuckDB fixtures and four independent P7 files
(Brotli, LZ4_RAW, Gzip, nested), full/range bytes, normal+racy signed
requests, padding truncation and bit-width/parity. Compare the current
direct parser, not the former double parse. Compose against pristine
owner with one new producer stamp; retain both Linux builds and exact
inverse. A follow-up packed-lazy layout is independent, not included.
[Arrow's parser work](https://arrow.apache.org/blog/2025/10/23/rust-parquet-metadata/)
motivates attribution; it targets a different parser and supplies no
numbers for this reserve.
