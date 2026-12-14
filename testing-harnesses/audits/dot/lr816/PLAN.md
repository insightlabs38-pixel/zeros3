# LR816 · Bounded grouped-compaction maintenance without tomb debt

[ACOS (FAST 2026), §3.3](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
prioritizes containers by deleted data. [DisCoGC (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/bian)
explicitly prices replacement copying. [LogDrive (OSDI 2026),
§§2–4](https://www.usenix.org/system/files/osdi26-vickers.pdf)
separates durable state and derived sequencing in a very different,
distributed system; it is not evidence that local seals can be removed.

ZeroS3 currently rewrites every healthy eligible group in one pass.
In the existing deterministic diagnostic model, compare unbounded
native behavior and 2/4 MiB victim-input caps; price oldest-first,
largest physical dead-byte estimate, and reclaimed-vs-live ratio
under each cap. Preserve sequence order for copying selected groups,
and count tombs that must survive because an older group wasn't
selected. Record aggregate copy/scan work, largest pass, retained
space, backlog, and truth versus independent replay. This is
prioritization research, not permission to change durability or
claim exact disk savings. Do not test on a user's store.
