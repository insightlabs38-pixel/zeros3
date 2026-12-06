# Reproduce LR108

Go 1.27, selected MA167 SHA-256
92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba.
In a new module copy the engine as zeros3.go and code/*_test.go.
Run TestLR108BundlePhases and TestLR108InventoryShapes separately,
pinning P2/P4 and changing GOMAXPROCS to match. Execute
TestLR108ContradictionAcrossWindows too. Use code/summarize.py on
raw receipts. Stock clones the read-only input because it sorts in
place. Allocation columns are decimal MB of process allocation per
operation, and retained descriptor capacity is in rows, not bytes.
The first P2 inventory log precedes the capped prototypes; P4 has all.
Race qualification applies to full/thin native paths and contradictory
length controls, not timed samples. Fixture UUIDs vary by run; each run
independently requires deterministic output from its own snapshots.
