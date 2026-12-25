# DF185 held-out plan (written before the inputs were fetched; engine frozen at the commit that adds this file)

Development used synthetic stores only. Held out: real releases, by their publishers' own archives.

**Inputs.** H1 Sphinx 8.0.0, 8.1.0, 8.1.3, 8.2.0, 8.2.3 (PyPI sdists: text). H2 Node.js v22.10.0, v22.11.0, v22.12.0, v22.13.0 (nodejs.org linux-x64 archives: a large
binary and many small files). Unrelated control: Tornado 6.4.2 (PyPI).

**Store** (`lab_test.go.txt`, kind `real`), one per input set. Five owners:
`live`, a bucket in which each release replaces the one before, with a snapshot of each; `mirror`, a bucket with the last three releases under prefixes;
`tree`, a file tree with one generation per release; `disk`, a volume that holds the last release's files one after another, and a fork of it with 1 MB changed;
`other`, a bucket with the control. Then gc, repack at 100% and compact, so that the store is settled.

**Measured.** For each owner: `usage`'s logical, referenced, exclusive and charged bytes; what the pin's `stats -bucket` calls exclusive; and the truth: a copy
of the store from which the owner is deleted (objects, versions, snapshots, generations) and which is settled the same way, allocated bytes before less after, in all and without the journal and indexes. (A run on parts of Go's own tree, not held out, showed
that deleting 1390 objects writes more journal than some owners have records.)

**Expected.** 1. exclusive is within 5% of the truth without journal and indexes for owners with more than 1 MB of it: the rest is recompression in new packs, framing, journal and indexes.
2. The pin's figure is wrong for `live` or `mirror` by more than that, as it does not see versions, snapshots, volumes or trees, and counts bytes before compression.
3. Charges add up to the store's records exactly; referenced does not (it should exceed them by half or more).
4. Every report equals the directory's allocated bytes, and takes no longer than 1.3 times `stats`.
