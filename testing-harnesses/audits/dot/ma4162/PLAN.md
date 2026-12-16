# MA4162: real wide-schema native Parquet follow-up

MA4142 isolated lazy per-column reader state with modeled unused
column slots. Here build real 384- and 768-leaf files with the pinned
official DuckDB 1.4.2 writer plus deterministic SQL and Snappy
compression. Validate writer row and column counts, SHA and native
parsed leaf count. The 384-column input crosses a normal row-group
boundary; the 768-column input is a smaller wide footer fixture.
No production dependency added. The official wheel is verified at
the pinned PyPI SHA, extracted only into an ephemeral writer folder,
and not published or installed globally.

Compare one real typed page, footer and full native byte replay,
ordinary and race, with separate lazy columns/compressor factors.
The data corpus is generated for testing; width is actual on disk,
not an inferred prevalence of wide requests. Whole reconstruction is
proof-only once per arm. No signed server or cache latency claim.

Fixture generation was repeated from the same pinned wheel, and
both resulting file hashes matched byte-for-byte. To force this
rather than accepting existing valid files, run
`python3 ma4162/make-fixtures.py --rebuild`.
