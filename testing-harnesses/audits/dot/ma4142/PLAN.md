# MA4142: defer Parquet page state for footer and opaque slices

After existing recipe validation, the decoder allocates and initializes
a state entry for every leaf column even when the requested footer only
reads framing. Factor lazy column allocation from lazy compressor allocation.
Preserve exact page initialization, metadata work, dense behavior, and
the existing global replay-worker policy. Use three actual writer fixtures
with real hard-codec and nested pages. Also extend only the in-memory
validated recipe's unused column array to 768 entries to model request
setup on a wide schema. This is not evidence of a real 768-column archive:
no change to file, limits, metadata parse, or component reference table.
Compare footer-only, one typed page and complete replay normal/race.

[DataFusion's footer write-up](https://datafusion.apache.org/blog/2025/08/15/external-parquet-indexes/)
separates footer metadata callers from page reconstruction. The
[November 2026 cold-format study](https://arxiv.org/abs/2611.10398)
shows selection and writer geometry affect physical work. Neither
measures what this experiment varies: range-replay allocations after
a valid parsed recipe, with original bytes as the response.
