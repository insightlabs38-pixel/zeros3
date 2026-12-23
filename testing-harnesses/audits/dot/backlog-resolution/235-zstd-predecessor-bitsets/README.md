# Compact entropy predecessor bitsets

**Held strong reference (MA41-IDEA-01/LR29-IDEA-02)** against exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Prior origin-index study had small 115-segment frames and mixed results. Compress the five previously acquired real ZeroS3 source versions (concatenate sorted filenames, actual unmodified source) with zstd1.5.7 -3 default and target compressed block size 4096 and 1024, giving 229,2018,6198-block single frames. Native parser verified stream and complete native replay is byte-exact. None of these three frames contain fallback blocks; do not skip fallbacks in a native implementation.

Four bitmaps indicate block definitions of tree/LL/OF/ML. The latest earlier set bit is the exact preceding definition. Exhaustively compare every origin query with forward scan including position zero and frame end. Decode native tree/FSE state using the same parsers, compare complete state with stock zsSeek.state for 128 late-biased requests. Timed four rotated pairs, allocation including unchanged table decoding.

| Blocks | index allocated bytes | Build ms | 128 states median ms stock/bitset | Allocated bytes both |
|---:|---:|---:|---:|---:|
| 229 |128|0.006|6.76 / 5.19|3198616|
| 2018 |1024|0.018|5.05 / 3.95|3169408|
| 6198 |3104|0.157|8.75 / 4.85|3178896|

The longest real frame shows a 45% reduction of state reconstruction cost, with only 0.50 bytes/block additional index backing. The small-frame timing is host-variable; no native default based on it. Existing table decoding dominates allocation and stays unchanged. Native scope eligible long fallback-free frames, fully retained fallback path, derived cache accounting and end-to-end native range reconstruction next.

Reproduce archives: `cat wholetrace47/corpus/*.go.txt | zstd -q -3 -c > source-default.zst`; add `--target-compressed-block-size=4096` or 1024 for other archives. Input hashes in prior source receipt, resulting SHA in fixtures.sha256. Run TestBacklogEntropy235Predecessor with exact owner and test source, Go1.27 GOMAXPROCS=2, ZEROS3_BACKLOG_235_ROOT pointing to artifacts.
