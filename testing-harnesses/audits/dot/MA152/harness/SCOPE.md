# MA152 candidate: cost and coverage of cold-recode sampling

Move away from recall and into tier/rebalance classification. The current
packLooksCompressible path materializes a complete pack directory to retain
at most eight sampled entries, then opens the same pack again. Audit exact
same-result alternatives (single verified descriptor; streaming index visitor
keeping only sampled rows; defer 16 KiB input scratch until the first raw
probe), keeping full layout, duplicate, filename, digest identity and
error behavior. Check whether exact sample selection can be reproduced
without copying all entries or only on some layouts, and measure before
attempting any change in heuristics.

Separately characterize whether fixed positions miss heterogeneous
pack content or waste reads on metadata/dictionaries. Any lane-aware or
size-weighted alternative is a research control until actual native recode
results beat the original policy on independent families at bounded CPU
and I/O. Do not mistake classification speed for a storage gain or alter
trust/proof, on-disk format, retirement or movable thresholds. Reuse the
read-only remote-aware stub path and qualify local, offloaded, mixed raw
and restartable, and large-index controls where applicable.
