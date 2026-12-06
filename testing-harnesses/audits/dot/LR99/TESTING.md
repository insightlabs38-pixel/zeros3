# LR99 verification

Both alternatives passed the same-binary count/whole-proof panel at two
CPU widths and exact startup replay on ordinary and long-key real stores.
The suffix-only standalone variant passed all six targeted native tests and
all six again under race (2.731 s). They include the 80k direct comparison
panel, native namespace model, damage, hash chain, ordinary open, and
checkpoint history/multipart/tail. Both patch files reapplied byte-for-byte.
No full-suite, cold-drive, disk-size or deployment claim.

Standalone vet passed.
