# Reproduce MA208
Restore selected MA207 from ../RECENT_DF45.md. Apply patches/selected.patch
with patch -p1 --fuzz=0. Use three independent J1 binaries (base, cap-only,
borrow) via the patches in this directory or code/variants.py. Go 1.27.
Copy code/legacy_test.go.txt to the test tree plus the pinned root
store_test.go. TestMA208LegacyOpen uses MA208_N / MA208_TAIL of 128/0,
1024/0, 4096/0, 12000/0, 2048/24 and 2048/768. MA208_STORE must be a
true ext4 path. Run once with MA208_BUILD=1 to create a fixture, then
rotate all binaries three times with MA208_BUILD unset and MA208_MODE
labelled. The native runner checks publication, format and exact reads.

For seal, compile base and bounded-seal variants with code/seal_test.go.txt.
Clone the same 128/1024/12000 clean fixture afresh for each TestMA208Seal
and rotate the two binaries eight times. Never reseal the same clone.
Check raw/qualification.tar.gz for unchanged output receipts and races.
