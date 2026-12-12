# MA2410: qualify bounded multipart part pages

MA2407 found a very fast dense short-page path but a large sparse/tiny regression when numeric scans were unconditional. Keep the stock sort for small rosters. On larger ones, attempt a bounded numeric probe only when its worst-case normal-domain work is small; return early only on an exact page with an observed lookahead. Otherwise use a temporary bitmap with a stock fallback for any out-of-domain number. Nonnegative markers plus the observed in-domain lookahead make numeric early return safe even if an old private roster includes higher out-of-domain entries. No persisted index, member cache, request protocol or visibility change.

Compare to the untouched stock method across dense/sparse/late/tiny controls, including typed legacy-range inputs kept in the baseline order; run actual signed pagination/restart/replacement, concurrent part publication, race and both builds. The policy preserves [ListParts continuation semantics](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListParts.html) without claiming the synthetic selector speedup for HTTP.


## Result

Producer-stamped engine `261621d9a503ab13326f931361b0b84cde0efc69` on integrated DF84/85. Exact patch reapplication, seven focused checks, four race checks and CGO-free Linux amd64/arm64 builds passed. The untouched stock procedure and patched method returned equal pages in dense, sparse, late, empty and typed legacy-range cases. Real signed continuation, invalid query handling, restart and replaced-part behavior passed, along with concurrent creation of distinct part numbers. No on-disk state, upload validation rule or cache was added.

The both-path or method timing experiments in MA2407 are still exploratory measurements. MA2414 will measure the qualified hybrid directly, separately from network or foreground concurrency latency.
