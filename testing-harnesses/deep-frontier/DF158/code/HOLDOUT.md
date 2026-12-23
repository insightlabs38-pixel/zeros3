# Held-out plan, written before any of its inputs was fetched

Development data (used for every choice so far): Django 5.1-5.2 sdists, numpy 2.1.0/2.1.3 wheels, a synthetic 1 GiB volume.
Frozen by it: blocks of 1 MiB, key order, LZMA by default, the catalog and record layout. No choice is changed on what follows; defects may be
fixed, and are then reported.

Inputs (PyPI, exact versions): 
- text: sympy sdists 1.11, 1.11.1, 1.12, 1.13.0, 1.13.3 as snapshots of one bucket
- binary: cryptography cp39-abi3 manylinux x86_64 wheels 42.0.0, 42.0.8, 43.0.0, 43.0.3, unpacked, as snapshots
- adverse: those wheels and the sympy sdists as they are (compressed files), one snapshot after the other
- tree: sphinx sdists 7.2.0, 7.3.0, 7.4.0, 8.0.0 as generations of one file tree
- volume: ext4 images (1 GiB, mke2fs -d) of the same four sphinx releases as generations of one volume

Arms: `archive` (LZMA), `archive -compression gzip`, native bundles (one full, then changes-only deltas; per root), the closed store copied by tar,
the source directories as tar.xz (-9) and tar.zst (-19 --long), a git bundle after gc --aggressive (directories only), restic (its default).
Measured: bytes; create, verify, restore everything, restore one snapshot, restore one small file: wall, CPU, peak RSS, bytes read. Exactness: every
restored root against its source directory or image. Timings: two interleaved rounds, caches warm, nothing else running.
Expected: archive smaller than the bundles everywhere, within 25% of tar.xz -9 on text and binary; not smaller than the inputs on adverse data;
one small file costs reading under 5% of the archive.
