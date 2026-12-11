# MA1478: globally bounded tagged windows, grouped reads

Five rotated brackets of real native dictionary decoding for 8×16, 24×128 and 8×240 KiB contexts. All 8,000 records decoded to exact originals. Compare incumbent per-context sync.Pool, scratch with no prefix-preserving pool, one/two strong slots per context, and a single eight-slot global reservoir. The latter stores numeric fixture tags, not dictionary objects, and copies the entire prefix on a tag change. Cold output, dictionary identity and digests remain checked.

| Contexts | Stock retained / allocated | Tagged retained / allocated | Stock / tagged elapsed |
|---|---:|---:|---:|
| 8×16 KiB | 330 kB / 8.33 MB | 165 kB / 7.02 MB | 8.96 / 8.96 ms |
| 24×128 KiB | 2.76 / 30.20 MB | 0.59 / 21.15 MB | 26.15 / 21.66 ms |
| 8×240 KiB | 2.80 / 12.15 MB | 0.62 / 7.48 MB | 9.18 / 8.86 ms |

Retained heap is the delta after one forced GC, not RSS or an absolute maximum. The test deliberately groups eight reads per context; switch/copy rates and synchronization under genuine cross-dictionary concurrency are not established here. No default or production patch. Reproduce by applying the test-only engine diff to DF71/72 and adding the three Go test files to the checkout (uses the existing df72Text fixture helper). Run the test named in the raw receipt.
