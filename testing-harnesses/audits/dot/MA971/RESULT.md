# MA971: right-size the short SQLite reconstruction stage

Every SQLite partial request in the candidate can allocate an output-capacity of requested length + one rather than a fixed 256 KiB. The margin means exactly the expected bytes cannot fill and expose a stage until the producer succeeds. Both real SQLite inputs passed byte-exact verification over 1,280 timed direct native requests and four whole replays. The focused producer test passed on exact output delivered by two writes, followed by either success or a local verification error; errors exposed no bytes before fallback.

| Fixture | Lane | Allocated bytes per request | Paired wall ratio |
|---|---|---:|---:|
| dense-512 | node-crossing | 353,504 → 91,712 | 0.895 |
| dense-512 | one-page | 341,872 → 80,016 | 0.820 |
| dense-512 | spread-4k | 367,834 → 110,554 | 0.786 |
| dense-512 | wide-64k | 750,528 → 562,112 | 0.988 |
| overflow-4096 | node-crossing | 307,600 → 45,808 | 0.628 |
| overflow-4096 | one-page | 288,032 → 26,176 | 0.771 |
| overflow-4096 | spread-4k | 303,928 → 46,648 | 0.598 |
| overflow-4096 | wide-64k | 518,112 → 329,696 | 1.269 |

For a selected single-page range, allocated bytes fall from 342 KB to 80 KB and from 288 KB to 26 KB on the two fixtures. Short timing samples favor the smaller stage, but the 64 KiB overflow control is 1.27× slower. Qualify a **short-range-only** guard; do not assume a wide default or a signed-server speedup. Counts represent complete direct native readers and include page/metadata work; request-sized staging removes the dominant fixed allocation.
