# MA2804: size-scoped opt-in windows help tiny reads but not the holdouts

Follow MA2801 with an exact-owner diagnostic: choose 16 KiB
only for small raw records on hot sealed packs when no remote
body is registered. Wider or non-raw records and other window
callers retain 128 KiB. Checks and fallback unchanged.
Four arms (128, global 16, scoped 16, off), six rotated pairs,
two body-cache budgets. All 50,112 signed responses were exact.

- Tiny: scoped CPU 0.706–0.902×, wall 0.727–0.921× versus
  128 KiB; roughly 54–61% lower allocated bytes.
- Natural history: no allocation saving with scoped 16, and
  two uncached wall medians were about 14–18% higher. Wide
  cache-off middle phase was 1.247× wall. Since the larger
  records retain the original quantum, timing needs more
  isolation, not a claim that smaller windows caused it.
- Global 16 from MA2801 did not reproduce its warm wide timing
  loss here. Ordinary window-off still uses less memory and
  often less time on natural/wide fixtures.

Keep the existing defaults and retain the variants as diagnostics.
Do not override the remote guard or claim a general window win.
