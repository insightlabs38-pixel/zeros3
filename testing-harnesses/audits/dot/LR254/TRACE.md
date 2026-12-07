# LR254: native full-tar retention trace complete

All 8 pinned official releases passed native CDC chunk hashing, independent record compression round-trip and whole-stream chunk reassembly hash. 892 chunk occurrences across 106,905,600 plaintext bytes. Rebuild records.jsonl from the input hashes and included native test; validate raw/records.sha256.

Only 3.2%, 3.1% and 4.3% of encoded payload bytes in each newer complete curl tar match the immediately preceding tar's CDC chunks. Eight curl digests appear in all four releases. Lua's adjacent overlap varies 1.7%–19.3%, and no digest spans all four. This bounds the applicability of a past-repeat lifetime classifier in these release tar workloads; it is not proof of poor matching on general files. The pack-carry model is queued. [LR255](../LR255/PLAN.md) probes a file-local workload without claiming the archive-format bytes themselves have more shared chunks.
