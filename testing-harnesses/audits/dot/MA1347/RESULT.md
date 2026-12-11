# MA1347: sampling primary-owned rows fixes the measured price bias

Prototype only. Where the exact validated physical index contains
a different number of live rows than the primary usage census,
filter to primary locations before computing the strata. If those
totals still disagree, retain the original sampler. This leaves
the all-primary path and the verified record read unchanged.

On MA1346's 24 controlled two-pack layouts, the prototype rejected
all eight falsely admitted compressible-copy cases and preserved
all 16 correct decisions in the controls. In the reverse
text-primary lane, it estimated around 287 KB reclaimed versus
the 287 KB exhaustive primary estimate; the original estimated
236–249 KB. Sampled payloads remained roughly 60–64 KiB per
pack. This is benefits-estimate evidence, not measured repack I/O.
The next test exercises actual sealed source retirement and reopens.
