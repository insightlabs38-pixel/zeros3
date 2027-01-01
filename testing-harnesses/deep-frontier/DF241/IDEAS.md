# DF241 ideas beyond the mission
- Sync of archives that give every file one time (sdists, reproducible builds: 1970-01-01): a file of equal size is not read
  without -checksum, so a release that changes only bytes (pip's PKG-INFO, 26.2.1 to 26.2.2) keeps the old ones. A sync could
  read files whose time is the epoch, or every file when the host directory's times are all equal, at little cost.
- `tree|volume|records generations` list numbers only; an operator who works by age needs a `show` per generation (47 of the
  incumbent's 60 commands in the lab). A long listing with created times and commitments would serve scripts and retain alike.
- A lifecycle run knows which packs it emptied; it could hand the repack exactly those (the default 50% live threshold left
  3.2 MB of 70.7 MB released in mostly live packs until a full repack).
- GLACIER and DEEP_ARCHIVE as classes with S3's restore semantics over the remote tier (offload, RestoreObject, x-amz-restore),
  once a remote holds the cold packs; today they are refused rather than mapped to a tier that reads at once.
