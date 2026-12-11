# MA1278: calibrated client live heap with four signed bodies held

Replays MA1272's gated transport test: four sealed 15 MiB objects, three
interleaved paired rounds, separate loopback origin, same request setup
and two idle GCs before each baseline. While the bodies were held and
the bounded producers had each acquired their scratch buffer, measured
after one and two GCs. All 24 uploads had exact signed-object SHA readback.

| Additional client Go live heap | Stock buffered | Bounded handoff |
|---|---:|---:|
| Median, first held GC | 62,930,864 B (60.02 MiB) | 275,336 B (268.9 KiB) |
| Median, second held GC | 62,929,704 B (60.01 MiB) | 274,176 B (267.75 KiB) |
| Range after second GC | 62,924,128–62,936,832 B | 273,440–277,696 B |

The bounded workers independently counted 262,144 active scratch bytes
in all three rounds. The new baseline clears the warmed-pool confound
seen in MA1272; the new bounded deltas are observably above the exact
scratch component. This is a deliberately synchronized client-heap
interval, not RSS, kernel page cache, a peak guarantee, or a demonstration
that one incumbent offload loop processes four groups concurrently. The
transport-only test does not change source-read counts or provider behavior.

Reproduce on the pinned MA1272/DF69–70 base with the test files and focused
command in `run.sh`. The handoff is test-only; MA1275 separately checks
allocation parity with a simpler standard pipe.
