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

## Set 2 (written after set 1, before its inputs were fetched)

Set 1 (raw/held1.txt) met expectation 1 in 5 of the 6 owners concerned (`live` of H2: 8.8% over) and showed two faults. The lab's stores were not settled: raw packs were
compressed only once something was deleted. And in a store that is, a third of the bytes were in no owner's column: packs' references (section 4b4) stood
under "pack framing". They are now divided among the pack's records, by length. Set 1 became development data for this.

**Inputs.** H3 ansible-core 2.18.0 to 2.18.4 (PyPI sdists: text). H4 NumPy 2.2.0, 2.2.1, 2.2.2, 2.2.3 (PyPI wheels, cp312 manylinux x86_64: binaries and text). Control
MarkupSafe 3.0.2 (PyPI sdist). Store, owners and measures as before; the store is settled by the commands `gc`, `repack`, `compact`, `gc`, `repack`,
and one more copy is settled again with nothing deleted.

**Expected.** 1. Framing is below 2% of the store. 2. With references among what is shared, exclusive is an estimate: within 15% of the truth without journal and
indexes, or within 1% of the store, for every owner. 3. The other expectations of set 1 stand (2, 3 and 4).

## Set 3 (written after set 2, before its inputs were fetched)

Set 2 (raw/held2.txt, engine d79be59e) met expectations 1 and 3 and missed 2: exclusive was 41 to 73% above the truth for two owners of 3 to 16% of the store. A reference divided
by length goes also to raw records, which do not use it, and what an owner is given of it stays behind while others use the same phrases. Now only records coded against
a reference have a part of it, and it is a measure of its own, "coding". Sets 1 and 2 are development data for this rule.

**Inputs.** H5 mkdocs-material 9.6.0, 9.6.5, 9.6.10, 9.6.14 (PyPI sdists: text, icons). H6 SciPy 1.15.0, 1.15.1, 1.15.2, 1.15.3 (PyPI wheels, cp312 manylinux x86_64).
Control Click 8.1.8 (PyPI sdist). Everything else as in set 2.

**Expected.** 1. For every owner the truth without journal and indexes lies between exclusive and exclusive with its coding, or at most 3% of the store's records outside.
2. Framing below 2% of the store. 3. The pin's figure for `live` or `mirror` misses the truth by more than that. 4. The report equals the directory's allocated bytes.
