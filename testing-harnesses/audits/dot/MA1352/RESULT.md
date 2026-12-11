# MA1352: align ordinary offline raw-benefit sampling with carry

Qualified additive change on exact MA1345, and cumulative patch
on integrated DF71/72. Only selectRawGain for ordinary offline
raw-benefit repack uses primary-owned sampling when physical rows
and primary usage diverge. The old sampler remains for online
maintenance, explicit placement and general recompression.
If the filtered population still disagrees with the census,
fall back to the original checked estimator.

In the native overlapping-store holdout the old price was
121,140 B and actual reclaim only 83,280 B after copying
333,200 B. The patched offline dry run does not pick the
pack under the 104,120 B threshold; the online estimator
still returns its original decision. Incompressible and
compressible-owner controls pass, and every object reopens
byte-exact after actual carry. MA1351 motivated this limited scope:
explicit cold placement must keep 100 records where ordinary
repack needs only the 80 without a verified alternate.

Nine focused groups passed normally and under race, including
ordinary/online scope, concurrent serving, mixed compression
controls and producer identity. Both Linux builds and zero-fuzz
reconstruction passed. No format, codec, verification, or
protected-branch edits.
