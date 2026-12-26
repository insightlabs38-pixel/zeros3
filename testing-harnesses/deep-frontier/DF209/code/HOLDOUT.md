# Held-out plan (committed before any of this data was fetched or made; the engine is frozen at this commit)

Development data was: scipy 1.11.1-4 on ext4 (512 MB), SQLite seed 1 (256 MB).

`history.py` of DF176 makes the states, `lab.py` runs them: 3 rounds, arms in rotated order, server on loopback, every result compared with the state.
- **sk:** ext4, 512 MB, scikit-learn 1.4.0, 1.4.1.post1, 1.4.2, 1.5.0 (cp311 manylinux wheels). The last step is a minor release and changes most of the files.
- **sq2:** SQLite, seed 209, 256 MB, 4 states: scattered 4 KiB pages. Adverse for whole exports in bytes, and for `fallback`.
- `tools.sh` over sk (rbd merge-diff, nbdinfo, qemu-img, e2fsck), `kills.py` with 80 kills over sk.

Expected, sums over the steps, medians over rounds:
1. Every file exact; no kill leaves a wrong disk or a changed one without a receipt that says so.
2. `checkout` receives at most 1.1 times what `volume changes` names plus the maps, and at most half of what `export` receives.
3. `checkout` takes at most the wall time of `export` for sk. For sq2 no expectation: on development data the two were level (0.27 and 0.28 s), and `nbdcopy` of the whole was faster (0.15 s).
4. `checkout` writes at most 2.6 times the changed bytes to the host's disk (they are collected first).
5. `bitmap`, a client that knows only NBD, receives at most 1.1 times what `changes` names.
6. No expectation for `fallback`: with SQLite it received more than a whole export on development data.
