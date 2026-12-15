# MA3324: Retain only the 32-byte publication predecessor

Previously the transactional journal appended all new frames to
a copy of the predecessor, then kept a short slice into that
larger allocation. Take an independent copy of the exact suffix
instead. The old bytes are not modified or borrowed from write
scratch. Keep the short-frame case and existing acknowledgement,
watermark, unit authentication and recovery ordering.

Isolated suffix allocation for 40 iterations, median bytes:

| New frame bytes | Stock / repeat | Detached suffix |
|---|---:|---:|
| 73 | 5,760 / 5,760 | 1,280 |
| 16,384 | 738,560 / 738,560 | 1,280 |
| 262,144 | 10,814,720 / 10,814,720 | 1,280 |
| 2,097,152 | 84,215,040 / 84,215,040 | 1,280 |

These are scratch stress sizes, not actual journal write
throughput or representative group-size distributions.
9,409 boundary comparisons were exact, as were 40 real
Ten focused groups passed normal/race, including shared opens,
panic recovery and seal-sync faults. Both Linux builds passed.
successor suffixes against visibility.log and 13 reopened objects.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Builds](raw/build-artifacts.txt)

Exact DF99/100 owner `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`; stamped engine `113db053986570d70a7620a74c8b6e9c3a9836b3`.
[Forward](sealed-df99100-txn-predecessor-suffix.patch) and
[inverse](reverse-df99100-txn-predecessor-suffix.patch) target
their exact blobs. Do not stack independently stamped patches.
