# LR823 · Do sealed commit visibility hints pay before real compaction reads?

[CakeMask (FAST 2027 prepublication)](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf)
separates compact stable visibility from mutable version metadata;
[RASK (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/zhao)
shows the value of pricing ranges versus per-item indexes. Neither
has ZeroS3's ordered tomb or authoritative digest semantics.

Compare current exact digest lookup per scanned frame, a zero-live
group floor, and two snapshot projections of winning physical
offsets (sorted merge or bit map). A positive projection always
still checks the original digest/location. Every frame remains
scanned and validated in any later native design. Charge global
winner iteration, payload scratch, and probe counts separately;
no claim about JS timing, older-history decisions, or true lock
safety. Vary victim live density and unrelated winner inventory.
Unchanged exact oracle results are mandatory.
