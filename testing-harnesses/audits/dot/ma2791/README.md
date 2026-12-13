# MA2791: small pieces can cost more to schedule than to read

Three modes in one native binary: stock, don't prefetch pieces ≤256
bytes, and disable all pin prefetch (control only). Two archive
fixtures: tiny 64-byte pieces and wide 64 KiB pieces. Two cache
budgets, three consecutive phases, six reversed triplets.
All 22,032 signed responses matched source bytes, including full
and ranged responses. No timing counters in timed runs.

- Tiny, cache off: skip-only CPU 0.516–0.588×, wall
  0.829–0.885×. 5–6/6 paired wins for both. Each phase skips
  all 5,296 workers in a separate physical-work diagnostic.
- Tiny, default cache: skip-only CPU 0.551–0.657×, wall
  0.753–0.784×. Warm allocation was 2–3% higher, so the
  direction is CPU, not a blanket memory benefit.
- Wide: skip-only leaves every one of 195 scheduled jobs intact;
  timing includes a noisy late warm CPU ratio of 1.092× (4/6 losses).
  Disable-all has worse late warm controls. Do not disable prefetch
  globally or assume this tiny-piece win extends to ordinary CDC.

Use a clean exact-owner test with authentic mixed-size histories,
signed tiny/mid/wide cases and concurrent clients before sealing
any default shortcut. Existing eligible-prefetch limits stay intact.
