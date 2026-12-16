# MA4252: preserve the liveness mask instead of moving pack entries

On the real sealed 65,536-record half-live fixture, the read-only
mask+prefix candidate preserves the sparse candidate's allocation
savings (288,520→26,376 B bounded). With verified ext4 pages resident,
bounded median moves 1.98→1.60 ms and unrestricted 2.31→1.71 ms
against the incumbent (6/6 paired wins each). With no resident pack
pages, the matching medians are 2.63→2.17 and 3.47→3.25 ms.
Clustered half, quarter, mostly live and fully live controls also
retain the allocation benefit. Warm all-live zero-budget has no clear
timing win and is not a proposed hot path.

All four arms compare selected digest order, bytes, float bits and
errors; candidate input remains untouched. The hosted edge differential
matches 16,385 exact coordinates. Ordinary 720 and race 240 rows
use the same pack source, paired rotation and verified page controls.
These are isolated sampler times, not whole-repack throughput.
Next gate larger records from independent real byte sources and
qualify a standalone sealed-only patch before proposing a port.
