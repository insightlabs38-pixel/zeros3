# DF238 state

- Status: **DF238_READY**. Contributor slot 3 of group DF236-DF239; DF239 integrates, qualifies and publishes. Report: README.md.
- Owner token: df238-c1faf8072b17. Lease RELEASED 2026-12-31T21:05Z; renewal stopped. Continued from handoff 66b23524 by a second DF238 session.
- Baseline pin: research/next b811b52aa4a26b1c205571c9ff08f15621f937ce (DF232_COMPLETE DF233_COMPLETE DF234_COMPLETE DF235_COMPLETE DF232_DF233_DF234_DF235_INTEGRATED, all leases released), source 7151b02b, engine blob 1baf52aba7b0f17a40d9b176629462465becff13.
  Pin gates (DF235 raw/gate.txt): fast PASS 569 s, then authority PASS 2325 s, on 7151b02b (host ~2.5x slower, A/B shows no code cost).
- Predecessor slot DF234: READY dc19df41, released, integrated at the pin. No recovery needed.
- Supplementary (owner, DF238 only): investigate whether workspace and branch dependency tracking can reuse the dependency-lifetime mechanisms of derived computation; DF208 lets automatic retention remove a branch's required merge base; preserve it where it fits, without retaining unneeded generations.
- Cost map (pin, source read): `compose` (DF163, DF199) puts ranges of any root into objects, tree files and volumes by naming chunks,
  but records no recipe and depends on no source; "a tar stream goes into objects only": nothing makes a tree of an archive's members.
  Recipes of DF133 generate bytes of one object. Domain derivations exist only per kind (DF218 corpora, DF225/DF227 projections,
  DF221 action results), each with its own records. Captures (DF179) are the only dependency lifetime: a capture generation keeps what it
  names from retention, a prune of the series lets it go, and `Made` members go with the last record. Tree branches have none:
  `retain` removes the common generation (DF208 limit), and a merge is then refused.
- Compared: (a) derivations of file trees from immutable inputs by a fixed set of declared operators (select, copy, unpack of tar, gzip and
  zip, placement), each unit keyed by operator version and input identity, reused across generations from the retained records;
  (b) lazy composed view objects with a recipe: compose already gives exact objects by reference, laziness adds a read path and no reuse;
  (c) derived Parquet projections: overlaps DF212-DF215 and DF213 already selects without writing. Selected (a).
- Selected scope (section 16zu2, `zeros3 derive`, /_zeros3/v1/derive): a derivation is a series of captures; each record has
  derive.json (recipe, its structural ID, operator versions, input commitments, units with keys and outputs, output tree commitment) beside
  capture.json, whose members are the inputs (tree generations, a snapshot made of an object prefix) and the output tree generation (made).
  So the record holds its inputs and output against retention, and `derive prune -keep N` ends that lifetime. Uncompressed tar members and
  stored zip members are files by reference to the input's chunks; compressed ones are decoded. A refresh starts from the last recorded
  output: unchanged units cost nothing, moved ones are copied by reference, zip members are reused by the SHA-256 of their compressed bytes.
  `derive verify` decodes again from the recorded inputs, writes nothing, compares every file.
  Invariant: the output generation is a function of recipe and recorded input commitments only; a record is published after its output, and
  never for an output with a conflict or a refused member. Seam: DF239 reconciles the typed root layer; owner scoping left to DF239.
- Supplementary selected: a dependency of the same kind for branches. `retain` (retainRoots) keeps, beside what captures name, the newest
  common generation of every tree with each tree its head took from or that took from it (or generation 1 of a fork in its place). A merge,
  a sync of the branch or its deletion moves or ends the hold, so one generation per live pair is kept at most.

## READY (2026-12-31)
- Candidate source: research/df238 ce25bd5b (tree 48e6e575), zeros3.go blob 1c6301d7; section 16zu2 lives in zeros3.go after 16zu
  (zeros3_df238_engine.go is gone), source map regenerated (toc_check PASS for zeros3.go and zeros3_test.go). Tests:
  zeros3_df238_test.go, zeros3_df238_server_test.go, lab zeros3_df238_lab_test.go (tag df238lab), seed testdata/fuzz/FuzzDF238Decode.
- Evidence: raw/tests.txt (focused normal and retire-all, race, fuzz, 36 retention neighbours, times), raw/lab.jsonl (3 rounds),
  raw/mem.txt, raw/retain.jsonl, raw/zip-reuse-bound.txt, raw/data.txt (sha256 and URLs of the lab data). No fast/authority gate run (DF239's).
- Changed beyond the new section: retainRoots (holds of branch bases), ServeHTTP route, discovery `derive`, main dispatch, import
  compress/bzip2; fixtures TestDF208Lineage and TestDF200GenerationTiers delete the now kept generation by number (same assertions).
- For DF239: add the new tests' times from raw/tests.txt to the measured test-cost file; reconcile the typed root layer; owner
  scoping of /_zeros3/v1/derive is not offered (as captures); retention cost is linear in the number of trees (README).
