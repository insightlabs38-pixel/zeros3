# F46 ideas beyond this audit's scope

- File-aware volume import (cross-modal sharing): an importer that reads an ext4/XFS image's extent maps could cut a
  volume's data at file-extent boundaries and chunk each file extent with CDC, so a VM image and the same files stored
  as objects share chunks. Measured here: an image stored as one CDC object shares little with the tree's objects (see
  raw/view), and fixed 4 KiB volume blocks can never equal a >= 16 KiB CDC chunk. Needs a filesystem parser in the
  engine (format risk) and an evaluation on real VM images; not justified by this audit's workloads.
- Sub-block patch extents (WSBuffer-like) only matter for writes smaller than the 4 KiB block (512-byte sector
  writes). None of the measured workloads issue them; revisit with a real guest trace that does.
- A volume as an S3-readable view without export: GET of a generation through a typed, read-only S3 path that never
  claims an object SHA-256 (the commitment is not one). This is a client-visible contract change (R6 territory).
