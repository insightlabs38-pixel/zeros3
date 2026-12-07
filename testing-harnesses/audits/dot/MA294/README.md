# MA294: faster bitmap union does not accelerate the whole cover

**NEGATIVE_WITH_EVIDENCE for selection.** LR171's isolated word-level union ran faster on already-proven positions. Test actual integration: use popcount to mark newly covered bits, and scan the gaps of a packed mask with trailing-zero operations. This does not alter witness discovery, exact keys, source decode/SHA, or the terminal suffix/prefix predicate.

| Complete local proof | Heap old → bitmap | Candidate / stock A/A |
|---|---:|---:|
| 8 KiB repeated context | 394 → 408 KB | 1.191× / 1.239× |
| 8 KiB distinct context | 1,384 → 1,376 KB | .898× / .937× |
| 64 KiB distinct context | 7,570 → 7,512 KB | .988× / 1.012× |
| Native 24-record accepted context | 472 → 482 KB | .964× / .937× |
| Native 24-record refused context | 484 → 489 KB | 1.009× / 1.035× |

All logical byte and witness outputs match. At 64 KiB the mask storage fell by about 57 KB, but the maps and scan already dominated; local whole proof was near A/A. The repeated native shapes did not benefit materially. This is a practical boundary on the LR171 kernel result, not a claim that bitsets are broadly ineffective. Retain preview as an alternative if profiling ever shows terminal coverage union or gap scan material after other costs change. [Reproduction](REPRODUCE.md).
