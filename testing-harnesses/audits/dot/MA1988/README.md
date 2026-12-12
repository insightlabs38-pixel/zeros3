# MA1988 — reuse backup verifier scratch, preserve exact input reads

The production verifier still uses the same LimitedReader, reads
until the same EOF, and performs the same SHA-256. Only the 32 KiB
maximum temporary I/O buffer is retained across a verification
operation and sized lazily for the largest file needed so far.
Each call passes the same effective slice length as the old copier.
Empty files use one byte; directory-only images allocate no buffer.

[MA1986](../MA1986/) corrects the fixed-buffer negative control
from MA1983. Across six paired rotations the 384-file image allocates
1.40 → 0.52 MB, with no material change for all-empty images.
No firm CPU claim. The standalone patch tests two concurrent valid
images with boundary sizes, then managed backup and restore against
the project's signed loopback server. Engine blob: `7249f322ad2dd08db30e6182262e313a0a0044d9`.
