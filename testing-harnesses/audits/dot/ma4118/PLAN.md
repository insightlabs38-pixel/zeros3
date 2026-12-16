# MA4118: model base depth under interleaved retirement and a new head

The small true-trajectory prefer-mode test compares deepest selection
with a strict single residual hop after older roots are retired. Here
separate deepest, shallow-preference with a deeper fallback, and a
hard one-hop control. Use four actual row-aligned checkpoints per family,
including a new held-out acquisition, all over 1 MiB. Retire the first
two before writing the fourth, then retire the remaining predecessor.
Add a fresh standalone latest-only store as an independent no-ancestor
control, not a claim about the temporary cost of rewriting a live
store. Track actual ext4 bytes and candidate depth at each point, verified
component-source bytes on latest sparse ranges, exact current signed
output, normal/race, and retain clean fallback behavior. Blocks and
source counters are not physical-device I/O or latency. This is an
explicit prefer-mode structural experiment, not a change to the
ordinary serving optimizer or a promotion to default.
