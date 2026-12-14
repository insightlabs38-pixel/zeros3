# MA3127 · End the optimizer's warm scratch at its consumer boundary

The DF95/96 optimizer can keep the last target block's scratch maps
after it has finished generating delta candidates. These maps can
still reference programs that no later generation phase consumes.
A test-only arm drops the six scratch references before representation
work. It does not change candidate retention or verified apply programs.

The exact DF95/96 owner (e2a62797) matched four complete option graphs
in both normal and race lanes. Two narrow-roster fixtures had 30 or
61 leftover estimates, with 62,832 or 137,984 raw descriptor bytes
reachable through the scratch maps. The candidate maps held zero.
Two wider-roster controls already retained none. All eight checks
(including subtests) passed in each lane, with the DF28, DF53, and
DF96 owner-related controls unchanged.

These are charges for buffers referenced from these maps, not proof
that every counted byte is unaliased, freed immediately or absent
from process RSS. No engine change is selected; MA3136 checks genuine
release families and cold versus reused options.
