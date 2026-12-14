# LR859 · Scrub scheduling at equal full coverage

[Schroeder et al., §5](https://people.cs.umass.edu/~phillipa/papers/tos.pdf)
compare sequential and staggered scrubs under several latent-time models.
The gains shrink when arrivals are decorrelated. The
[FAST field study](https://www.usenix.org/legacy/event/fast08/tech/full_papers/bairavasundaram/bairavasundaram_html/)
finds correlations, but its blocks and disk populations are not ZeroS3
packs or independent cloud placements. [Active Block Hashing, §§3, 6](https://publikationen.bibliothek.kit.edu/1000198250/193553108)
separates what is protected from how it is read. Its forensic scope
does not justify skipping any pack owned by ZeroS3's physical scrub.

Stock scans tier-by-tier in digest order, and only charges whole
selected packs. The seeded model preserves every pack and charges the
same full-cycle bytes. It compares the current ordering with byte-fair
tier interleaving, using 20,000 random incident phases per lane. At
balanced tiers, the p95 time to first detection of a within-tier
four-pack event fell from 75.9% to 52.6% of a cycle, but for one
affected pack per tier it rose from 44.7% to 63.7%. With a dominant
cold tier, the cold-only p95 moved just 58.1% to 56.1%.
Single-pack incidents showed near parity. These are equal-byte
model results, not actual throughput, cloud lag, or disk failure rates.

Hold a default change: per-tier bandwidth and correlated failure
domains are not observable from pack names, physical packs can differ
in verification cost, and a changed traversal would need a different
resume contract. Do not use sampling as a replacement for full scrub
or add a persistent coverage ledger for this experiment.
