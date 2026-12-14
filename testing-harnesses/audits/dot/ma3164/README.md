# MA3164 — bare-file CopyN in actual local pack repair

On the pinned owner, compare the real offline repair routine when the
local staging copy is allowed to expose a bare file descriptor. The
alternative is not used for a remote overlay. Each run stages and
verifies the same 12,589,520-byte pack, built from official curl bytes,
repairs a header, and restores the exact bytes. All 21 repairs and
reopen checks pass. Seven paired triples include an identical-stock arm.

Whole operation CPU median paired ratio is 0.830× versus stock and
0.874× versus the same-code control (five of seven over that control).
The identical-stock/stock ratio is 0.949×; one stock round had a large
scheduling outlier. Go allocation falls about 2.2% across all pairs.
Wall is noisier and staging bytes are unchanged. This suggests a real
local CPU opportunity but does not justify adoption from one archive.
MA3167 uses all six balanced arm orders with an independent libarchive
holdout. No remote, lazy-stage, physical clone, or format changes tested.
