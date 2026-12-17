# LR1112: exact scheduling bound for same-generation maintenance reuse

[Scaling the IO Wall with Declarative IO (OSDI '26)](https://www.usenix.org/system/files/osdi26-athlur.pdf)
coordinates flexible maintenance requests before their deadlines rather
than trying to keep whole scans in memory. ZeroS3's plausible analogue
is work inside one local, pinned immutable pack generation, such as two
background scans whose jobs need the same bytes. A mandatory restore
proof or a later inspection of a reused object name must not inherit
an earlier scan's result. [Timelock Drive (OSDI '26)](https://www.usenix.org/system/files/osdi26-rosenblum.pdf)
also shows why isolated retention differs from an ordinary linked artifact.

The hosted model groups exact read identities including generation.
Within each group, service at the earliest uncovered deadline covers all
intervals containing that time. This greedy rule is optimal for each
identity with no queue limit: any schedule must cover the earliest
ending interval; replacing its serving point with the deadline cannot
lose another currently uncovered interval ending earlier. Inductively
repeat. A constructed 168-request trace requires 105 reads with compatible
generations and overlapping windows, or 168 when task ownership is kept
separate or deadlines are shifted apart. The model ignores finite I/O
concurrency and persistent proof state and has no observed ZeroS3 throughput.

The first useful native probe is to record genuinely overlapping
immutable pack reads in one background cycle and account for inode
changes and starvation. Keep full remote-proof and foreground contracts.
