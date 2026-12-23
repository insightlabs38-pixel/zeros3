# 212: exact namespace dirty-key compaction before graph-log overflow

**Held broad candidate.** D49-I4 seeks bounded rebuild cost. Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, experimental replay fb9fb525b4f8c6e1da8f59886fdad65c7d37fc6a.

The namespace delta is a set of changed keys per table, sorted and deduplicated by the existing graph advance, not a sequence of mutations. Candidate discards only an exact repeat of the last key. At existing cap, a bounded sample of exact keys decides whether to sort/compact both logs; actual compaction is exact, the sample never drops keys. Require 25% headroom or retain the original overflow/full-rebuild path. No new trust, changed cap, omitted distinct key, skipped rotation/manifest proof or ownership action.

Actual native initial 2048 objects, then 4096 ordinary updates across 1,16,128,2048 keys. Focused cap1024 to exercise the actual overflow and incremental native behavior (not the default cap fixture). Each mark compares exact chunk/manifest root multiplicities, UUIDs, lengths and live sets against an independent full native scan. No destructive collection. All ordinary stock and experimental native tests pass.

| Hot keys | Stock mark | Candidate mark | Stock ms | Candidate ms |
|---|---|---|---:|---:|
|1|rebuild|delta|16.97|16.90|
|16|rebuild|delta|19.08|26.14|
|128|rebuild|delta|21.71|24.84|
|2048|rebuild|rebuild|20.47|19.26|

Retaining all newly added historical roots makes a delta not necessarily cheaper than rebuild at this small scale. Candidate delta allocation ~13.5MB vs full ~12MB. For actual default cap 262144 exercised as a standalone exact log admission on 600000 events:
- one hot key, stock overflow 19.85ms/22.58MB, candidate retained1 key 3.34ms/16B, no cap pause;
- 16 keys, stock overflow25.70ms vs candidate retained75744 keys36.63ms, max measured cap call9.53ms;
- 4096 keys, stock overflow33.21ms vs candidate retained83904 keys76.70ms, max measured cap call26.09ms;
- all unique, both overflow, candidate at-cap sample58µs vs stock601ns.

Avoid accepting broad compaction that repeatedly regrows a hot log and sorts under the namespace lock. Last-key dedup is useful, and a sorted prefix of exact already-compacted keys could avoid regrowth after the first sorting pass. Evaluate that separately, plus a genuine retained-history-prune workload in which net changes are small, before deciding. No relaxation of graph verification or resource cap.

Reproduce with exact DF143 source, experimental.patch, supplied fixture/helpers. Run TestBacklogGraph212RepeatedKeys and TestBacklogGraph212DefaultCap. Producer identity and byte-exact replay pass; held variant not race-qualified.
