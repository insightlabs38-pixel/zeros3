# MA1138: Concat-only sparse reads preserve producer fingerprints

**Qualified narrow alternative, not a selected default.** Bare DF67/68 baseline, separate from MA1136 and MA1137. The [exact standalone patch](serving-only-sparse-df6768.patch) changes only fresh, validated manifest-backed serving roots whose representation is Concat with stored members. It compacts offset points before cache insertion and uses a narrow source adapter; every existing producer and the generic descriptor type/reader stay intact. This intentionally avoids other codecs' concrete-source-dependent trace and decoded-window behaviors.

Both normal and race passed 144 exact signed packed ranges, deep Verify, no fallback, dense 48-ref control and sparse 128/640 proofs. Array capacities were 392/32/160 B. Strict identity and zero-fuzz reconstruction passed. The [full producer fingerprint block](raw/producer-block-proof.txt) remained byte-identical; only the whole-source stamp changed. No C/O/P rekey from this path in the tested build.

Tradeoff versus MA1136: narrower Concat serving coverage, an extra verified representation open on cold qualifying loads, a temporary dense offset array before compaction, and duplicated serving traversal. This is not yet evidence it is the better rollout choice. MA1139 measures the recurring cost separately against identical source data. No wire or production changes.
