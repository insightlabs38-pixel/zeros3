# LR852 · What to coalesce after an exact durable transaction group

[F2FSJ](https://www.usenix.org/conference/osdi25/presentation/cui)
separates ordered durable logging from consolidation of physical
journal apply. [DJFS](https://www.usenix.org/conference/fast25/presentation/yoo)
reduces logged bytes by recording changed regions; that is a separate
idea, not permission to drop ZeroS3 versions. [DisCoGC](https://www.usenix.org/conference/fast26/presentation/bian)
combines discard and compaction and tracks interrupted discard.
Unlike its block interface, ZeroS3 pack hashes bind the data region.

The replay checked 3,072 prefixes. Installing only each key's final
history list preserved per-record history sequence, current roots,
conditions, and every object-side hint. It reduced modeled history
installs from 17,440 to 930 for eight hot keys, but only from 15,484
to 14,615 for the spread fixture. This changes neither journal frames
nor versions. Only the in-memory history overlay is a candidate.
Concurrent consolidation, optimizer notifications, and real traffic
still need independent native checks.
