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

# Second plan, written after the first was read and before its inputs were fetched

The first run (raw/holdout1.jsonl, engine 95892a53) missed one expectation: binary was 69% above tar.xz -9, trees and volumes about 110%.
Reason: versions of a path or of a large file lay further apart than a block. Changed since, on Django, numpy and the inputs above, which are
development data from now on: content is numbered by path, place in the file and version instead of by version, for trees and volumes too; content blocks are
4 MiB instead of 1.

New inputs: text SQLAlchemy sdists 2.0.20, 2.0.25, 2.0.30, 2.0.36; binary lxml cp312 manylinux x86_64 wheels 5.1.0, 5.2.2, 5.3.0; tree Twisted sdists
22.10.0, 23.8.0, 24.3.0, 24.7.0; volume ext4 images (256 MiB) of the same four; mixed: all of these in one store, one archive against all their bundles.
Same arms and steps. The first engine (95892a53) runs on them too, for size and restore times.
Expected against the first engine: binary, tree and volume at least 10% smaller, text no larger; restoring only the last version reads more.
Expected against tar.xz -9: within 60% everywhere. One small file under 10% of the archive.
