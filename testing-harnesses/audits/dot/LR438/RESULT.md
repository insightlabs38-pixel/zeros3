# LR438: multi-object threshold holdout

**Decision: reject a fixed positional sampler as the default.** A more
dispersed probe is a better candidate to study, not a finished policy.
Pinned integrated DF69/70, same 35% threshold, eight packs containing 16
or 18 live objects, four native arms. Each fixture has one dominant pack.

| Shape | Forced allocated saving | Prefix | Three centers | Wider dispersion |
|---|---:|---|---|---|
| Shoulder low | 33.61% | rewrite | rewrite | rewrite |
| Shoulder high | 39.18% | skip | rewrite | rewrite |
| Periodic | 22.41% | skip | skip | skip |
| Split bursts | 44.79% | rewrite | rewrite | rewrite |
| Center gaps | 44.79% | rewrite | rewrite | rewrite |
| Center peaks | 28.01% | skip | rewrite | rewrite |
| Real content below | 34.41% | skip | skip | skip |
| Real content above | 36.09% | skip | skip | rewrite |

Each experimental method fixed the middle shoulder miss; dispersion also
fixed the above-threshold real-content miss (~3.25 MB of allocated pack
space). All methods still mistakenly rewrote the lower shoulder, using
5.58 MB of engine pack writes; both new probes added a false rewrite of
6.05 MB on the centered peaks. Error counts were 3/8 prefix, 3/8 centers,
and 2/8 dispersion. Wider dispersion encoded 0.51–1.17 MB of probe material,
versus 1.35–1.50 MB for three centers and 1.57–1.68 MB for the prefix;
unequal realized probe sizes are part of these implementations, not proof
of equal-budget superiority. 1,056 signed checks (528 ranges and 528 whole)
were exact after reopen; each arm passed deep Verify. The physical quote is
file allocation; neither elapsed samples nor engine pack writes establish
device throughput. Follow up on randomization, variance and abstention in
LR439; no format changes.
