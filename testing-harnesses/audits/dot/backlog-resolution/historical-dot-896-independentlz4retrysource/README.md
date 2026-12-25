# Unit 896 — LR48 actual independent LZ4 packed range retry
Exact original DF167, test-only reference and complete actual frame/producer proof unchanged from 894. 894 stopped at fixture compaction because publication units were already packing data. Retry with explicit split writer, actual physical raw compactStore packs required, and same per-range fresh store/native pack trace. No change to native engine, exact range or proof; preserve explicit original failure. Actual raw compressed control plus whole native recipe replay and selective per-block representation-index reference, six independent and six linked full controls.


Exact original historical artifact sha256: faf8890d7dc78bf3d36873c9d921e875a6cca14851e4551efdd97a48d1665110. Independent study or checkpoint; not a cumulative patch.
