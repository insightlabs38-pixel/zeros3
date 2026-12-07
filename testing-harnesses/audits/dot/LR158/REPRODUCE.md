# Reproduce LR158

Standard Python only. Run `python3 code/catalog.py > catalog.csv 2> counterexamples.txt`. Both files compare byte-for-byte to raw receipts after checking SHA256SUMS. See code/frozen.md for the original bounds. The atomic reference is an oracle, not a runtime state machine. Native counterpart: MA253 tests ordinary transient snapshot membership and MA254 tests one prospective process-local generation.
