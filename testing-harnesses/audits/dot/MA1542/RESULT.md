# MA1542: better visibility does not imply a better remote read policy

**Do not enable periodic sampling in the existing controller.**
Used MA1541's observed response body bytes with a bounded periodic
EWMA while GETs were active, feeding the unchanged DF71/72 piece
and prefetch thresholds in a test-only arm. Ordinary signed remote
range reads went through the real cache fill path with isolated
cache keys. Each of 12 runs returned all 88 requested ranges
exactly, fetching the same 44,302,336 payload bytes.

- Fast burst at 150 MiB/s target: 88 GETs in all runs, one active
  sample, and two stable paired runs with no clear total-time win.
  The third baseline stalled locally; don't claim that pair.
- Metered stagger at 35 MiB/s target: five active samples; 107–111
  GETs versus 88 (+22–26%) for the same bytes. Total time rose
  4–28%, and small-read p95 rose 10–45% in every pair.
- The sample arrives earlier and starts subdividing large reads
  earlier. With finite shared slots, the extra requests contend with
  small demand. The useful measurement capability from MA1541
  remains separate from changing decisions.

The risk is an actual paired local control reversal, not a reason
to remove existing verification or shrink range workers blindly.
Any future estimator proposal needs a split/GET-count guard and
a real holdout, not just a more accurate bandwidth receipt.
