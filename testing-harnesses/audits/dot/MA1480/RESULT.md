# MA1480: tagged windows with cross-dictionary concurrency

Run 17,280 native LZRC replays with four readers, three rotated brackets, and cyclic, skewed, and burst schedules. Every output byte and digest matched. Under the scheduler, cyclic per-worker sequences do not imply a global alternating order. Measured median tag hit rates were 49–54% in the cyclic case, 71–77% with skew, and 73–75% in bursts.

With 24×128 KiB dictionaries, tagged vs stock allocation fell 17–33% across all three schedules; post-GC retained heap fell 62–92%. Timings were mixed: bursts 52.1→41.6 ms, cyclic 43.5→44.9 ms, skew 41.9→43.0 ms. With 8×240 KiB, tagged skew took 16.9 versus 15.8 ms despite lower allocation, and the global untagged scratch control retained less heap in that panel. Small 16 KiB tests showed essentially no timing advantage beyond the burst. Do not promote a default. Next compare segregated byte capacities and stable dictionary identity in actual signed responses if an isolated patch still has a measurable advantage.

This is a test-only engine diff, not a codec or check change. Apply it to DF71/72 and add the three accompanying Go tests. Run the test named in the focused receipt.
