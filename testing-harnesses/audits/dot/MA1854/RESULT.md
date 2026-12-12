# MA1854: Extra cover-scan scratch is not selected

After the grouped coverage prototype, reuse a worker's stored and decoded
buffers for exact coverage scans. Writer transport and final publication
keep their existing ownership and checks. A separate arm skips computing
a stored hash whose return value was ignored in this scan only; the
decoded digest and any transport hash are still checked.

Native cold LZRC repack, three pairs per shape. Allocation medians with
grouping alone, scratch with old hash work, and scratch without the
unused hash were 23.89 / 22.98 / 22.98 MB (stock) and
30.75 / 29.26 / 29.56 MB (Go source). The scratch-only CPU median was
slower on stock (109.5→115.9 ms) and faster in the source fixture
(106.5→97.1 ms); skipping the redundant hash did not consistently help.

Every run kept the same dictionary and transported 380 exact payloads;
output lengths/digests and 54 signed post-reopen whole reads matched.
The extra scratch accounts for under 5% allocated bytes in these native
lanes and has mixed CPU behavior. Leave it out of the clean grouped
patch. Reproduce via adjacent test and generator with the MA1837
prototypes, pinned DF79 and LR596 corpus.
