# DF189 state

- Status: ACTIVE. Contributor slot 2 of group DF188/DF189/DF190/DF191. DF191 integrates, qualifies and publishes.
- Owner token: df189-f982de21929a. Lease until 2026-12-25T15:30:30Z.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE
  DF184_DF185_DF186_DF187_INTEGRATED, all leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF185: READY 3e5a6168, released, merged in the pin. No recovery was needed.
- Scope: the full reachability traversal (`gc`, `verify`, `stats`, explicit passes, the first mark after a restart) and the live graph.
  Measured on the pin, 1M objects of 256 B (790 MB store): an open store holds 109 MB of heap; the graph adds 169 MB for good; a traversal
  peaks at 1440 (mark) and 1390 MB (verify) resident. Roots are held as text, and each manifest is in five tables.
- Invariant: the same live set, issues (order, subjects), counters and graph as the pin; every table stays exact (full digests); no format, feature or flag.
- Seam: sections 12a, 12b (`reachStep`, `digestTable`, `rcTable`, `liveGraph.uuids`), users of `ReferencedManifests`/`ManifestSHA`, `ownerMarks.begin`.
