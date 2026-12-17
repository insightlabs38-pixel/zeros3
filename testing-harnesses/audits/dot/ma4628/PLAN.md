# MA4628: bind the packed backup test directories to actual ext4
The MA4604 launcher identified ext4, but Go 1.27 testing.TempDir uses
GOTMPDIR, not merely TMPDIR. The first MA4604 receipts cannot be
called ext4. Bind both variables *inside the test* before the first
TempDir call and assert the actual fixture's filesystem magic.
The build remains on the temporary filesystem. Repeat only the
corrected mount-specific holdout, with the same exact packed data
and signed proof controls. No device-level performance inference.

Supplement per-process Linux counters with actual allocated blocks
for regular files, counted once per device/inode across the two
generations so a verified hard link is not double charged. Directory
and journal blocks are outside that footprint. Distinguish retained
blocks from total device writes.
