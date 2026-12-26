# Held-out plan, fixed before the data was fetched (2026-12-26)

One application of three parts at home, a copy of its first state in an independent store. A workspace takes it to the next state; its changes go to the other
store as a file, one file is added there, and both come home and are applied. No package named here is in any earlier report.

| part | first state | next state |
|---|---|---|
| `site`, a file tree | wheel of streamlit 1.38.0, unpacked | 1.39.0 (its scripts have new names and are minified: adverse) |
| `disk`, a volume | 256 MiB ext4 image with the wheel of celery 5.3.0 (`mke2fs -d`) | 5.4.0, a new image, so that files lie elsewhere |
| `docs`, objects | sdist of wagtail 6.1.0, unpacked | 6.2.0 |

If a version does not exist, the next higher one of the same minor release is taken. Three rounds of code/lab.py, new stores each; stopped stores but for the edits. Medians. Compared:
- `workspace export` (lzma, gzip, off), against a full archive of the same capture with the same coding, and against an archive on the base archive (`-base`), which is what the pin can write for
  a store that has the base, if the base's file is still there on both sides;
- from the file to a store that can be used: import of the changes against import of the full archive, and against extracting files from it.

**Expected.**
1. Every tree, image and object read from home, away, the full copy and after the way back equals the inputs.
2. The file (lzma) is at most 0.6 of the archive on a base and 0.5 of the full archive; metadata is under a tenth of its records' bytes.
3. Writing it takes no longer than the full archive with the same coding. Importing it takes at most 1.2 times as long as importing the full archive.
4. The other store grows by at most 0.7 of a full copy's size, stored compressed.
5. Reading everything takes at most 1.3 times as long there as at home.
6. Going back: the file with one new small file is under 50 KB; applying takes under 0.1 s and adds under 1 MB.
