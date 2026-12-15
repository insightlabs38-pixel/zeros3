# MA3852: one producer stamp for three bounded-memory fixes

Compose the root FIFO retained-ticket cleanup (MA3788), ZIP rejected-table
and wide stored-body memory fixes (MA3792), and canonical executable
publish write split (MA3822) on one pinned DF108/109 source. The patch
excludes deferred CAR indexing, archive base selection, remote hints,
Git changes and executable replay scratch. It is independent from those
other stamped artifacts; do not stack their regenerated stamps.

The regular lane exercised 15 top-level checks including existing
producer identity, executable lifecycle, signed root/ZIP survival and
real wheel pressure. The race lane exercised 13, including the exact
mixed metadata holdout. That holdout drives 64 root replacements and
interleaved exact real Pydantic wheel and Windows PE clips through the
same 256 KiB parsed cache. It is not an additive benchmark or a change
of cache size defaults.

Reproduce with `bash ma3852/run.sh` from the checked recovery overlay.
DF108/109 base a3312015460ea99e451a681aafd875b38edab760 was pinned
by MA3782, with
engine e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47. The two patch
directions and cross-build hashes are recorded by the runner.
