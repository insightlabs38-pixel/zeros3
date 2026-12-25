# DF158 independent first-pass snapshot group numbering reference
Snapshot uses are already sorted by bucket, key and version. The original first pass nevertheless constructs a group map and allocates composite strings for every distinct key. Use a monotone group ordinal for this sorted run, and carry the number of snapshot groups as the offset for later volume/tree groups. Preserve exact original numbering, even when a manifest was already present and no new content record is emitted. Leave second pass exactly stock (unit578 separate). Test only, same real 2K/8K source-derived snapshot histories with actual volume and tree, native complete exact canonical portable archives and independent verification, plan CPU/allocation. Keep any production patch separate until evidence. No format or verification change.


Exact original historical artifact sha256: c8b52ca4c011f362deeda37e09ff2dd902b9d3f71f7dfcad346112fa358ded3e. Independent study or checkpoint; not a cumulative patch.
