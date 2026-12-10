# MA783: Admitted one-pass metadata archive verification

Benchmarked against MA775’s already reused two-pass frame buffer on exact DF63. The prototype scans each physical frame once, checks page identity and leaf rows against the checkpoint, and verifies exact contiguous child coverage, complete root reachability and bounded frontier state. Valid reversed frame order used the unchanged exact fallback in every attempt. Empty native archive also matched. No new format or write behavior.

| Native fixture | Producer-order CPU | Producer allocated bytes | Reordered fallback CPU / bytes |
|---|---:|---:|---:|
| 960 rows | 0.878 | 1.004 | 1.020 / 1.118 |
| 2,880 rows | 0.838 | 1.004 | 1.006 / 1.046 |

Warm measured fixture, nine interleaved repetitions of 24 verifications per arm. Native sizes narrowly/comfortably passed the 12% CPU gate, 8/9 and 9/9 directions, unchanged archive report. The 960 reordered control paid extra scratch allocation because the prototype opened a second verifier on fallback. MA785 will independently test normal GC and share the prelude and frame. Keep this as research code until stronger qualification; no cold-media latency, memory-footprint, or valid-order narrowing claim.
