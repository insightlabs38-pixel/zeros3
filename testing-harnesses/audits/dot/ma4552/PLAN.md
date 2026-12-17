# MA4552: signed offload holdout for the qualified index flight
Run against identical read-only DF117/118 owner and the clean MA4546
one-stamp variant. Create real signed objects, tier and offload to a local
signed S3 server, reopen, and replay exact whole/range outputs. Use
deterministic 4 KiB/64 KiB probes across pack offsets; compare physical
GET counts as a control, not a timing or WAN improvement. This isolates
the flight patch from unselected compact/index budget prototypes.
