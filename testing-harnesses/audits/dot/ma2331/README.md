# MA2331: exact LRU bookkeeping over verified sidecars

Read one genuine offloaded sidecar under 16, 256 or 2,048 distinct local hardlinked paths. Two stock labels, fast tail no-op and intrusive constant-time LRU, five interleaved repeats, 1/8 clients at two Go execution threads. The measured readIndex path was fully resident. A separate capacity-limited 21-step trace through real files verified the same order, eviction victim and byte charge across all four arms. 11,796,480 timed metadata lookups returned the expected verified directory.

| Resident sidecars | Linked LRU CPU across workload cells vs two stock labels |
| ---: | ---: |
| 16 | 0.29–0.50× |
| 256 | 0.027–0.216× |
| 2,048 | 0.005–0.039× |

The tail-only change handles a single repeated key but did not consistently improve rotating traffic. The linked case avoids the O(N) slice search and copy once the code has already looked up the node. These are hot metadata-hit costs under controlled cardinality and equal policy; not claimed as object-request speedups or cloud-scale throughput. The larger fixtures duplicate one real sidecar to isolate bookkeeping, not as a realistic diversity model. Proceed to signed replay with seeded resident sets and a clean bounded patch only if it holds.

Reproduce with the exact pinned Go source via `bash ma2331/run.sh`. Restore raw output by joining gzip/base64 parts in lexical order, base64-decoding, gunzipping and checking the SHA. `python3 ma2331/analyze.py ma2331/raw/native.log` asserts the paired matrix.
