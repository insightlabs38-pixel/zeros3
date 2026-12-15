# LR937: accurate accounting and useful admission are different questions

[SCION (May 2026), §§ 5.1 and 5.8](https://arxiv.org/html/2605.01055v1)
separates object misses, byte misses and CPU overhead. Its fast policy
threshold is specific to the tested simulators. [Caching Policies based on
Object Sizes (October 2026)](https://arxiv.org/html/2610.21035v1) separates
size-sensitive admission from retention and prices skewed size distributions.
[FAST '26 HARE](https://www.usenix.org/system/files/fast26-ye.pdf) explicitly
models the backend costs that change with cache allocation. For ZeroS3 we
infer that one miss metric cannot price retained table bytes and reparsing.
None of these papers measures ZeroS3 or implies adopting a new cache policy.

`node model.js`: idealized weighted FIFO, 72 objects, four 9,000-access
synthetic traces and three capacities. Arms: 0 reports underestimated table
charge; 1 charges modeled backing; 2 also lets a 24-entry witness admit a
table up to half-cache on its third miss. Do not confuse modeled resident
bytes with actual allocations or modeled parse weights with CPU time.
Independent resident sums and fixed per-arm miss counts are cross-checked.

- At 768 KiB and stable reuse, corrected charge eliminates modeled overshoot,
  but weighted work rises from 22,995 to 132,167 ticks. Witness admission
  improves that to 89,048, yet throws out more small residents.
- At 768 KiB during a sequential sweep, corrected charge reduces misses
  4,244 to 1,016 and weighted work 271,366 to 239,975. Promotion made that
  point worse. With shifting reuse, the correction cut misses 4,747 to
  2,353 while increasing size-linked parse work; flat or root-heavy
  weights instead value the correction.
- At 2 MiB steady reuse, all policies tie. In the small-only trace at
  768 KiB the old estimate retained more objects by exceeding the physical
  model budget. That is not evidence for undercharging.

No witness cache or policy selector adopted. MA3724 first measures actual
retained backing, real admission crossings and exact compressed replies.
If native misses rise materially, price parse and occupancy separately
before proposing a conditional guard or increase in the configured cache.
