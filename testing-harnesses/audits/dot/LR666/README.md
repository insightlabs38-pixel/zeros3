# LR666: cross-release first in a fixed delta shortlist

[Cross-Backup First, October 2026](https://doi.org/10.3390/electronics15204712)
prioritizes earlier-backup chunks in sketch lookup; we tested the age-first
ranking idea on native ZeroS3 encoders, not the paper's chunk index or causal
backup ingestion. All release members are visible offline. Each side checks up
to four unique digest candidates and shares an independent DEFLATE alternative.
The control uses overlap of ZeroS3's sketch features plus a same-path bonus;
the variant sorts historical before current release, otherwise retaining rank.
All trial envelopes decoded to their exact source bytes.
Pinned DF80/81: `4074ce8cc838b1dfee37962979978d1adcefa1ea`.

Sixty continuously named but changed members, 20 per source family. Both sets
of trials selected the same output length in every case and a historical base
in every case. Selected totals curl 17,896 B, nginx 6,710 B, zstd 20,953 B.
No added age-first rule warranted for these ordinary version tracks. This lane
does not cover first-seen/renamed paths, where the same-key bonus is absent,
or what happens once historical bases are pruned.
