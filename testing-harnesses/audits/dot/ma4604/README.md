# MA4604: mount-specific holdout refused on harness inspection

The launcher checked the workspace mount, but the test used
testing.TempDir under Go 1.27. That API consults GOTMPDIR;
the harness set only TMPDIR and inherited a build directory
on tmpfs. A successful proof or zero write_bytes counter does
not establish an ext4 backup run. Do not use these receipts
for ext4 metadata, write or latency claims.

MA4628 is the independent corrected case: both temp variables
are set within the running test, and it checks filesystem
magic on the actual test directory before opening any store.
The separate MA4602 directory fixture used explicit workspace
paths and is unaffected by this harness defect.
