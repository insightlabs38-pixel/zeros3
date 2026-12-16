# LR996: newest-root anchoring and the rewrite bill

- [LoopDelta, ACM ToS 2025](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf): sections 4.3–4.5 encode selected older sparse-container bytes against a newly written base, then reclaim older copies during GC. They explicitly favor direct encoding when inversions do not repay extra writes. ZeroS3's explicit checkpoint history lets us isolate direction independently of candidate discovery.
- [Cross-Backup First, 2026](https://www.mdpi.com/2079-9292/15/20/4712): section 3 separates historical membership from sketch similarity. Here geometry is exact and all candidates are historical by construction; this is evidence to keep discovery and reachability separate, not to import their sketch index or throughput.
- [Residency-Aware Rewriting, 2026](https://www.sciencedirect.com/science/article/abs/pii/S0167739X2600422X): public author abstract distinguishes container locality from rewriting coverage. Not a complete paper read. Our calculation measures compressed inputs only, not container moves or time.

Run `python3 lr996/model.py ma4106 ma4118` with the existing pinned native fixture inputs.
Real aligned samples: four checkpoints, three tensors each, OLMo/Pythia/Smol, widths
16/64/256 KiB. Exact byte-plane XOR inverse and zlib decoding are checked for every
candidate. Compare static standalone and oldest-anchor, the exact storage oracle over
one-hop **past-only** placements, and continuously re-anchoring all historical leaves
to each newly arrived checkpoint. Charge newly emitted compressed records and simultaneous
old/new closures at each arrival. Cold request source includes complete intersected records
(de-duplicated within request). No engine/format, disk blocks, header/journal, or device timing.

At 64 KiB, newest anchoring vs best past-only uses 3.6% less OLMo and effectively equal
Pythia across four retained versions, then 31.6/32.4% less with two versions and 44.5/45.7%
less with one. Isolated latest compressed inputs fall roughly 45%. But continuous re-anchoring
writes 2.5–2.6× as many bytes and peaks at 1.7–1.8× before GC. Smol at 64/256 KiB
gets no latest gain, and re-anchoring raises four-version storage around 1.5%; its tiny
16 KiB all-version optima can retain an unnecessary anchor after pruning. Check the JSON
rather than treating the all-retained oracle as an expiry policy.

Hold on every-arrival re-anchoring. MA4166 is the smaller native experiment: one rewrite
after confirmed retirement, no change to previous live roots, charge real staged space and
check signed historical geometry where applicable. Do not assume matching ratios.
