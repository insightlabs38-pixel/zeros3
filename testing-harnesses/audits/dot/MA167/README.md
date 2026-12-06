# MA167: Reuse decoded recipes while rereading and verifying their pages

**Selected as a reusable patch, not landed in the engine.** Ordinary J2
page replay already remembers the immediately preceding whole recipe.
For rotated roots, keep a bounded set of decoded immutable refs keyed by
root and logical size. Unlike returning a new cache hit directly, reread
and check the root and every leaf with the original digest and geometry
rules. Once those exact bytes are authenticated, their length/hash strings
do not need re-decoding. Give root and leaf readers separate private
bounded buffers. No new persisted field or cross-open cache.

The new set holds at most 48 recipes and 12,288 references, skips recipes
over 1,024 refs, and exists only during one replay. The previous one-entry
fast path retains its established behavior. The repeated page-read count
did not decrease: this is less decoding and allocation per verified read.

| Native warm replay | Allocated before → after | Paired time | Page reads before / after |
|---|---:|---:|---:|
| 12 overlapping recipes, 2,400 writes | 99,752,120 → 5,630,800 B | 0.359× | 4,824 / 4,824 |
| 32 unrelated recipes, 2,400 writes | 108,389,136 → 7,129,008 B | 0.361× | 4,864 / 4,864 |
| 28 recipes written once each | 3,536,008 → 3,145,496 B | 0.907× | 56 / 56 |
| Eight simultaneous rotated replays, soft 64 MiB heap | 653,829,332 → 45,532,036 B | 0.369× | 29,312 / 29,312 |

The existing one-entry case was roughly even in time, and gained about
69 KB of temporary allocation. Sixteen decoded slots missed the 32-way
rotation; 32 and 48 both retained it. Scratch alone helped but did not
remove ref-string allocation. Hex interning alone helped overlap, but was
not added: the combined exact decode reuse already removed more work.
Missing nonconsecutive cached leaves still fail and previously decoded refs
remain valid through subsequent scratch reads. All measurements are local.
