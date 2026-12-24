# Held-out plan (written and committed before any of this data was fetched; the engine is frozen at the commit that adds it)

Development data was: Alpine 3.20.0-3 (nocloud, uncompressed), CirrOS 0.6.3, Debian 12 genericcloud 20261209 and 20261217, scipy 1.11.1-4, SQLite seed 1.

**A. Published images, with their originals** (`published.py`). Arms: image (this change, `capture -original`), pin (raw content and the
qcow2 file, each imported as a volume), pin-state (raw content only), pin-file (qcow2 file only).
- Ubuntu 24.04 minimal amd64, releases 20261203 and 20261211, one after the other into one volume.
- CirrOS 0.5.2 and 0.6.2 x86_64.
- Fedora Cloud Base (newest release whose qcow2 can be fetched) as a likely adverse case: its zlib may be zlib-ng.
- Expected: every compressed cluster of Ubuntu and CirrOS is rebuilt; Ubuntu's settled store (`repack -apply`) is at most 1.10 of pin-state
  and at most 0.60 of pin; every file and every state exact. For Fedora no expectation except exactness; whatever share is rebuilt is reported.

**B. Changing images** (`history.py`, `lab.py`, 3 rounds, arms in rotated order).
- ext4 with pandas 2.2.0, 2.2.1, 2.2.2, 2.2.3 (cp311 manylinux wheels), 512 MB disk; SQLite seed 77, 4 states, 256 MB disk.
- Expected, sums over the later states against `nbd`: at most 1/3 of the wire bytes and at most half of the wall time, for both; first
  capture and whole restore within 20% of `nbd`; SQLite wire bytes at most 1.4 times what changed by 4 KiB blocks; a trusted delta
  restore at most 1/10 of the wall time of a whole one for pandas. Stored bytes not above `nbd` by more than 3%, unsettled and settled.
- `sync-raw` and `sync-qcow2` are controls without an expectation.
