# F24-I003 direct locator ordinal mark reference
Prior 138 derives compact bitsets only after full native mark. Here a complete healthy ordinary current/history/snapshot manifest producer feeds exact full-digest locator ordinal bits directly in sealed local stores; independently compare with native full mark afterward, plus actual dead physical primaries and negative digest tests. Record array size, actual allocation and wall with distinct vs shared source-derived fixtures and reopened store. No persistent metadata, destructive maintenance, authority or representation policy change. Existing locator memory not included in bitset cost; fallback maps and native manifest traversal still retain memory.

## Result
# 1008 — exact direct locator ordinal producer, held

Twelve actual healthy native passes (two source-derived stores, before and after reopen, three repeats) passed independent exact chunk and manifest membership, negative keys and complete native physical primary membership. Each has 4,096 original keys, overwrites, deletions, retained snapshot and native history prune, deep verified. Distinct 4,438 chunk/4,438 manifest roots and 6,940 actual dead primaries; shared 160 chunk/4,438 manifest roots and 6,258 actual dead primaries. No digest fallback entries.

| Mode | Phase | Mark bit arrays | Native digest arrays | Direct cumulative allocation | Native cumulative allocation | Direct median wall | Native median wall |
|---|---|---:|---:|---:|---:|---:|---:|
|many|sealed|3,984 B|486,112 B|6.202 MB|9.137 MB|26.81 ms|16.37 ms|
|many|reopen|3,968 B|486,112 B|6.201 MB|9.136 MB|28.63 ms|16.00 ms|
|shared|sealed|2,752 B|486,112 B|6.201 MB|9.118 MB|23.90 ms|16.82 ms|
|shared|reopen|2,720 B|486,112 B|6.200 MB|9.118 MB|25.58 ms|16.59 ms|

Unlike #138 the candidate is produced before building any native complete comparison table. At this small/moderate scale direct mark bits are 122–179x smaller than the native digest arrays, and cumulative allocation falls roughly 32%. However wall is 1.42–1.79x slower. This does not bound total heap or compare equal proof scopes for nonordinary roots, nor justify replacing native reachability: full native scan includes journal and all root types, direct reference uses ordinary healthy manifest enumeration only. Existing locator memory is common; no production GC or persistence changes. Follow-up raw manifest rows and one exact locator traversal per reference, keeping the same independent native equality proof, may avoid transient text and duplicate lookups. Hold as a reference until evidence supports the full path.
