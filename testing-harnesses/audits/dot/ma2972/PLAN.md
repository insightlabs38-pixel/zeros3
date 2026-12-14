# MA2972 · Reuse one measured authority-record size across stats subtotals

Test LR829's same-capture accounting on integrated DF92/93.
Keep a temporary size vector in the same order as the complete
successful roster. Total, live and orphan accounting use that
same measured entry; if a classification digest is missing or
non-monotone, use the existing exact fetch. Keep decisions,
tomb handling, validation, component costs and manifest/read
behavior unchanged. The capture for an individual record is
coherent; the full report still isn't a filesystem snapshot.

Trace the whole global and prefix report in grouped, mixed and
converted-legacy ext4 stores. Compare stock, one lookup only,
size vector only, both and a separately interleaved A/A arm. Do not add earlier ratios.
Only natively faster, exact candidates merit a clean patch.
