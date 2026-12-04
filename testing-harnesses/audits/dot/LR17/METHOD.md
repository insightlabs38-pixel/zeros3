# LR17: bounded exact digest inventories

The native baseline sorts full 32-byte keys plus lengths; distinct-heavy maps were expensive in MA27, and the duplicate-heavy sampling win was modest end-to-end. Compare in-place prefix/radix distribution, compact index ordering, and bounded run compaction across independent density, skew, and preordered cases. Full digest equality, lengths, lexicographic order and real output bytes are mandatory. Preserve testable algorithms, negative results and native fixtures. No production default or protocol change.
