# DF234 ideas (beyond the mission)

- Media-aware record order: when an archive is written for media, place each root's content blocks in as few columns as possible
  (a root per medium where it fits, shared extents with their first user), so a recall mounts fewer cartridges. Measured here: the
  last volume generation lies on 3 of 4 data media because records are ordered by key/path then version. It changes the archive
  layout (and so the ID), not the media format.
- Repeated-recall reuse: a recall of the next generation could start from an earlier job's staged slices of the same set (they are
  proven by slices.bin) instead of mounting again.
- A verify pass over a job's staged slices (`recall -check`) that unmarks a slice damaged after staging, so the next run stages it again.
