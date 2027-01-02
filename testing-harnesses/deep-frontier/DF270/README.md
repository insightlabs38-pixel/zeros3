# DF270: documents changed in parts, in segments that generations share (section 16zz32, `zeros3 records doc`)

Contributor slot 3 of DF268-DF271; DF271 integrates and runs the gates. Pin research/next cd62e7e7 (DF264-DF267), engine blob 08ae5dfe. Host 4 vCPU, 15 GiB, ext4, Go 1.27.5. MB = 10^6 bytes.
Used: RFC 6901 and 6902 (read for this), 7396 and 8785 (their tables of examples), the public json-patch-test-suite 1.1.0; 16zz4, 16zz7, 16zx, DF236, DF245, DF260. Dremel from knowledge only: its levels tell where a column's values belong, here the text says it. Nothing ported.

## Gap and choice
A JSON value in a collection was written whole for a change of one field (chunks of 64 KiB), and read and parsed whole for one path or one index. Compared: **whole rewrite** (baseline); **an overlay of patches** folded at 32;
**segments cut at places of structure by their content, in groups, with what each does to the nesting (taken)**. A flat list of segments was modelled and dropped: the list alone was 90-300 KB an edit at 6-12 MB. Rows by path were
not built: an insertion at the front of an array renames all rows after it. 2, 4 and 8 KiB segments were measured; 4 KiB is taken: 2 KiB write 24% less for an edit of 1 MB and take 38% more alone and repacked.

## What was built
- **Edits**: RFC 6902 and, beyond it, `absent` (null is not missing), `set`, `splice`; merge patches; of many documents, of every document of a range (a field renamed where a `test` holds), with ordinary operations, all one generation or nothing. Conditions by head, presence, version, `test`.
- **One text a value**: RFC 8785, but numbers by their exact decimal value. `exact` keeps given bytes until the first edit; `original` finds them in the generation that has them. Names twice are refused, or the last counts on request (GitHub's own API description has them).
- **Any value to others**: get, scan, diff, merge, export (now without what the base's record had), archives, captures, owners, gc, queries. Indexes of 16zz7 and JSON queries read only the members they name; indexes go on in the edit's own transaction.
- **Differences** of two generations as RFC 6902 patches; `check`; what comes from elsewhere is cut again from its text before it has a name. Root version 6, store feature `recordsdocs`; old builds refuse. HTTP below `doc/`, also for owners; CLI.

## Results (raw/lab.txt; p50, p95; A/A of whole rewrites within 3% at p50)
| one edit of a document of | 8 KB | 102 KB | 1.05 MB | 10.5 MB |
|---|---|---|---|---|
| ms: whole / **segments** / overlay | 0.95 / **0.90** / 0.76 | 2.3 / **1.2** / 0.89 | 13.4 / **1.3** / 0.96 | 124 / **1.3** / 0.76 |
| KB written | 9.2 / **4.2** / 1.4 | 103 / **12** / 2.0 | 526 / **11** / 1.5 | 423 / **13** / 2.1 |
| ms, one path read | 0.10 / **0.09** / 0.33 | 0.80 / **0.14** / 3.0 | 7.5 / **0.19** / 17 | 75 / **0.25** / 158 |
| ms, all read | 0.08 / 0.09 / 0.35 | 0.17 / 0.27 / 2.2 | 2.1 / 2.4 / 11 | 22 / 23 / 99 |
| MB, all generations online | 1.9 / 1.1 / 0.44 | 20.7 / 2.4 / 1.2 | 122 / 3.7 / 7.7 | 47 / 12 / 19 |
| MB, repacked offline; head alone | 0.10, 0.008 / 0.10, 0.008 / 0.09, 0.008 | 0.12, 0.013 / 0.15, 0.024 / 0.09, 0.013 | 0.24, 0.056 / 0.27, 0.114 / 0.17, 0.056 | 0.88, 0.74 / 1.36, 1.25 / 0.70, 0.52 |

- **Real revisions** (26 of GitHub's API description, 7 MB; 26 of MDN's browser data, 12 MB): a revision writes 0.30 MB for 3.1, and 0.71 for 9.1 (p50); as patches 6.4 and 15 ms for 41 and 77; all of them online 22 MB for 81, 57 for 220.
- **Index** by two paths of 24 documents of 1 MB: made in 5 ms for 155; brought on after an edit in 1.2 ms for 13; edit and index in one decision 3.1 ms.

## Proof (raw/)
- **judge.txt**: code/export_read.py, Python from the section's text, reads the exports: all 104 generations are the canonical text of the real files, by both ways, and what rows say of 16,234 distinct segments is so in their text.
- **code/oracle.py**, an own reading of the RFCs: 60,000 random cases, sizes as they are and very small, 0 differ; 24,605 of them also compared with jsonpatch and rfc8785; the public suite, 91 of 91; the table of RFC 7396, 15 of 15. 276 cases are in testdata.
- **tests.txt**: 11 tests and a fuzz target, both modes; a model through random batches, gc, repack, exports; every read failing in turn; damage; forged summaries; race. **defects.txt**: 62 of 62, after seven that were missed at first led to tests, or to code that went.
- Found on the way: a failed read was told as "no such place", which an edit of a range would have passed over; a remembered place that did not move when a whole read opened groups before it (1 of 20,000 cases, after a simplification here).

## Negatives and limits
- **Repacked offline, whole rewrites are smaller**, up to 1.5 times over a history of single edits, 1.8 times over GitHub's revisions (1.3 for 2.3-2.5 MB) and 2.4 times for one generation (MDN's history goes the other way, 7.5 for 4.8-4.9): long chunks compress better, and digests do not. The gain is in writes, time and online space.
- **Putting a whole document costs 1.6 times as much time** (67 for 41 ms at 7 MB): it is cut at 250 MB/s. Large patches too: 1.5 MB of operations, p95 339 ms.
- An overlay writes least, and reads a path 20 to 600 times slower from 100 KB on; folding brings back the whole write. Not offered.
- SHA-256 of a document's bytes is in no row: scans and diffs read structured documents whole for it. `original` opens the generations backwards, one by one.
- Text that repeats itself with a short period is cut by length only: a change before it moves all its cuts (few distinct segments all the same). Documents have at most 16 MiB, 512 levels. Elements have no identity but their index; two sides' edits of one document still conflict in a merge.
