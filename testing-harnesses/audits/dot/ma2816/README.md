# MA2816: already-verified canonical index CRC

**Hold.** The second CRC construction can be removed without substituting a footer claim for verification. In the trial, the scanner checked actual bytes, reserved zeros, canonical fields, row count, layout and the computed CRC. It compared each decoded row to the writer's expected row. The second footer read still compared every byte, and existing payload verification and signed replays still ran. No change to format, writes, or verification scope.

96 complete paired-arm runs across V1/V2, short raw, 65,536-row dense raw, 8,192-row compressed and 65,536-row native seals. All 1,056 signed responses and complete file identities agreed within their cells. The compressed control uses the existing body-verification path, not a claim that its publication logic changed.

| 65,536 rows | V1 median paired CPU | V2 median paired CPU |
|---|---:|---:|
| Raw publication | −8.0% (4/6 faster) | +0.1% (3/6 faster) |
| Active seal | −6.6% (5/6 faster) | +1.4% (3/6 faster) |

There was no consistent CPU or wall-time win across versions. V2 dense construction, outside the changed phase, was 15% slower in the candidate arm, so this run cannot resolve small time differences cleanly. Allocation savings were only around 3–4 KiB in dense work, not a heap-size win. Retain the diagnostic; do not promote it. See [paired receipts](raw/paired.log.gz) and [measurement summary](raw/summary.json).
