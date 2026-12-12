# LR626: Serialize bounded manifest frames and verify exact restore

The private experiment writes an explicit header, block lengths
and codec bits, ordinary archive prefix and suffix, and either
compressed or raw manifest bytes per frame. Restore reads back
the file, reconstructs every original byte, and passes the
ordinary whole-bundle verifier. Raw frames are selected if
compression cannot repay its cost.

Four workloads include a grouped copy fanout, alternating copies
of two distinct roots, tiny distinct and wide distinct content.
Compared target block sizes of 64 KiB, 512 KiB and 2 MiB and
ordinary whole-file compression. Large individual manifest
records would need their own frame; no format is adopted here.
File allocation counters in this run came from tmpfs, not ext4.
See LR627 for the separate physical-file control.
