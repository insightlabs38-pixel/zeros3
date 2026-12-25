# DF189 state

- Status: DF189_READY. Contributor slot 2 of group DF188/DF189/DF190/DF191. DF191 integrates, qualifies and publishes.
- Owner token: df189-f982de21929a. Lease RELEASED 2026-12-25T13:47:10Z; renewal stopped.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE
  DF184_DF185_DF186_DF187_INTEGRATED, all leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF185: READY 3e5a6168, released, merged in the pin. No recovery was needed.
- Scope: the full reachability traversal (`gc`, `verify`, `stats`, explicit passes, the first mark after a restart) and the live graph.
  Measured on the pin, 1M objects of 256 B (790 MB store): an open store holds 109 MB of heap; the graph adds 169 MB for good; a traversal
  peaks at 1440 (mark) and 1390 MB (verify) resident. Roots are held as text, and each manifest is in five tables.
- Invariant: the same live set, issues (order, subjects), counters and graph as the pin; every table stays exact (full digests); no format, feature or flag.
- Seam: sections 12a, 12b (`reachStep`, `digestTable`, `rcTable`, `liveGraph.uuids`), users of `ReferencedManifests`/`ManifestSHA`, `ownerMarks.begin`.
- Candidate: commit 14129fd2e29ae296e27bf77b121337024e4cb0ce; zeros3.go 5b50aef3583d13ba8a58f854ecbc85566548a518, zeros3_df189_test.go a12d69f7f20f452124d5b08e9fa519c26d271276. The commit after it changes only this file.
- Held-out and scale runs used engine dfe6531628c2b47dfeef7b2b7be4df3c6ef7dff4; the candidate differs from it in three comments and the order of two declarations.
- Evidence: raw/tests.txt, raw/defects.txt, raw/held.md (held.jsonl, scale.jsonl), raw/dev.md. Results, misses and the handoff for DF191: README.md.
- Taken: nothing. No section, store feature, format field, command, flag or route.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. Source map, producer stamp and test costs are those of the pin until DF191 regenerates them.
- Remaining obligations: none.
