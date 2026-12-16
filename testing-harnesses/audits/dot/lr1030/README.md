# LR1030: archive cache frontier changes with signed contention

Build a Pareto table from the actual MA4250 operating points. Axes
are configured cache cap, observed retained bytes, ext4 allocation,
archive pack input, and archive pack calls, all minimized.
Quiet and signed-competition cohorts and first/steady passes stay
separate. Another configuration only dominates if it is no worse
on all five measured axes and better on at least one.

In the ordinary final quiet pass, 8 MiB is the smallest tested
capacity reaching zero packed-source input on both stock families.
At 8 MiB under contention, Pythia stock still reaches zero but
OLMo stock reads 21,642 B. OLMo stock reaches zero under contention
only at 32 MiB in this panel, while the replacement still reads
211,163 B. Conversely, without reuse the replacement retains
fewer archive source calls but costs more ext4. The nondominance
table leaves alternatives rather than choosing a global cache size.

The [variable-size eviction study](https://arxiv.org/html/2610.21035v1#S3)
distinguishes object and byte goals. [3L-Cache](https://www.usenix.org/conference/fast25/presentation/zhou-wenbin)
emphasizes measurement of eviction overhead, and
[CacheLink](https://www.mdpi.com/2079-9292/15/13/2751) treats storage
tier and cache capacity as separate knobs. Neither the paper settings
nor their observed speedups transfer here. In particular, the
competition is imposed but its own cost is not part of our Pareto
score; retained bytes is an observation, not peak heap. No absolute
cache-size, time, or policy recommendation follows.
