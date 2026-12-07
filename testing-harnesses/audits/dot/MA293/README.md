# MA293: compact exact positions in the context-window index

**EFFECTIVE for distinct words; smaller repeat-case memory gains.** The map used a separately growing slice for each hash, even for a single position. A position+1 map head can be stored as a single integer with zero sentinel. When repeats exist, one contiguous next-link array holds additional positions; the array is never allocated for all-distinct buckets. Collision checks still compare full bytes. Repeated-group claiming from MA291 and every accepted coverage bit remain equivalent.

| Exact context cover | Heap old → new | Candidate / A/A |
|---|---:|---:|
| 8 KiB distinct | 2.17 → 1.38 MB | .741× / .994× |
| 64 KiB distinct | 13.86 → 7.57 MB | .657× / .984× |
| 8 KiB mixed | 1.41 → 1.01 MB | .850× / .985× |
| 8 KiB repeated | .442 → .393 MB | .924× / .981× |
| Native 24-record accepted context | 539 → 499 KB | .926× / .898× |
| Native 24-record refusal | 535 → 470 KB | .921× / 1.006× |

The eager variant overallocated for small repeated cohorts and remains a preview. The final constructor starts with a small capacity and only instantiates a next array after the first repeated bucket. One-worker confirmed distinct geometry at 2/8/64 KiB ran .720/.648/.636×; corresponding A/A was 1.006/.838/1.008. Native repeated timings are near controls; measured heap advantage is smaller there.

Checks compare exact position/coverage vectors on hundreds of inputs, including every byte's membership and predicate verdict, and use actual packed multiple records for the saved SHA receipt. No new stored metadata, decoder, hash function, or change to the content-retention rules. [Reproduction](REPRODUCE.md).
