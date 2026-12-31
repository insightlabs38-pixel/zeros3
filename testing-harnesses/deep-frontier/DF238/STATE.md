# DF238 state

- Status: ACTIVE (continued from handoff 66b23524). Contributor slot 3 of group DF236-DF239 (DF239 integrates, qualifies and publishes).
- Owner token: df238-c1faf8072b17. Lease until 2027-01-01T00:15:00Z (renewed 2026-12-31T20:12Z by the continuing DF238 session after the handoff).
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

## Handoff (2026-12-31; work stopped 2026-12-27 17:16Z by a platform interruption, continued in a new thread)
- Finished (this commit): section 16zu2 in zeros3_df238_engine.go (a separate file for now): recipe check and structural ID, inputs
  (tree generations, snapshot of an object prefix, reused when its entries are the same), units and keys, plan, conflicts and problems
  (nothing published, made snapshots removed), run from the last record (kept, moved from any retained output, cloned when a key
  repeats in one run, made), tar by reference, tar.gz/tar.bz2/gz/zip decoded, zip members reused by the key of their compressed bytes,
  pax global headers skipped, directories 0755/time 0, partial checkpoints and resume, records as captures (capture.json +
  derive.json + derive-units.jsonl), prune via CapturePrune, DeriveVerify, CLI `zeros3 derive run|show|verify|prune`, route
  /_zeros3/v1/derive, discovery `derive` 1. Supplementary: ftHolds/ftBases, retainRoots keeps the newest common generation of every
  live branch pair (or generation 1 standing for it); TestDF238BranchBase.
- Tests (zeros3_df238_test.go): TestDF238Derive, TestDF238Refused, TestDF238Trees, TestDF238BranchBase pass (go test -run TestDF238, ~0.4 s).
- Lab (zeros3_df238_lab_test.go, tag df238lab; code/HOLDOUT.md, code/check.py): one correctness round on 2026-12-27 before the buffer
  fix: Python check 0 differences on every output; A cold 8.4 s vs incumbent 5.9 s; B tar cold 1.16 s vs incumbent 1.65 s, written 54 MB
  of 306 MB (E3 <=5% missed: files under 16 KiB are copied, DF199's rule); B closure archive 57 MB, restored and verified; A warm
  ~2.1 s per release, 931 of 1783 deflated members reused per new wheel. Raw rows were in /tmp only: not kept, rerun.
- Half done: profile showed 25% in zeroing a 1 MiB buffer per member; fixed in this commit (one buffer per run, block reuse in
  deriveRA), not yet re-measured. Checkpoint accounting is the logical bytes of each made unit (rn.since += u.Bytes).
- Next steps: (1) rerun the lab: DF238_DATA=/tmp/df238data DF238_OUT=raw/lab.jsonl DF238_ROUNDS=3 DF238_CHECK=$PWD/testing-harnesses/deep-frontier/DF238/code/check.py
  go test -tags df238lab -run TestDF238Lab -timeout 2h . (alone, nothing beside it), keep rows in raw/; (2) a server test (POST/GET
  /_zeros3/v1/derive, CLI -endpoint), FuzzDF238Decode (deriveDecode on arbitrary bytes into deriveExpect: no panic), race on two runs
  of one series and a run beside FileTreeRetain; (3) move zeros3_df238_engine.go into zeros3.go after section 16zu (single file; imports
  merged), source map row, docs (ARCHITECTURE/OPERATIONS/PROTOCOL: derivations; branches: bases kept by retention), regenerate the
  source map (toc_check); (4) README, IDEAS, raw/tests.txt timings; (5) DF238_READY, lease released. No fast/authority gate (DF239's).
- Data (not durable, /tmp/df238data): A = botocore 1.35.40..1.35.45 wheel and sdist from PyPI (urls and sha256 from
  https://pypi.org/pypi/botocore/json, releases[v][*].url/digests.sha256); B = https://github.com/python/cpython/archive/refs/tags/v3.12.{6,7,8}.tar.gz
  and each gunzipped to .tar (python.org is not reachable through this environment's proxy). Record sha256 in raw/data.txt.
