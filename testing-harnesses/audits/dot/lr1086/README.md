# LR1086: version changes reverse Vortex and Parquet locality
Real Vortex 0.97.0 and PyArrow 26.0.1 files round-trip the same 128-column Arrow batches. Compare one 128-cell edit, sparse edits across all columns, and a true append of 256 rows. This fast screen observes same-offset equality and SHA-256 fixed-grid reuse only, not ZeroS3 CDC or retained allocated bytes.

A one-column edit left 1.659 MB of 1.659 MB Vortex unchanged at the same offset versus 0.462 MB of 3.552 MB Parquet. Four edits per column held 1.658 MB of Vortex equal, but 64-KiB fixed-grid reuse fell to 20.5 KB. On append, Parquet kept a 3.487 MB unchanged prefix, versus 12.3 KB for Vortex, despite Vortex's smaller whole file. The next MA4490 tests ordinary CDC and actual retained ext4 occupancy after pruning, which may reverse fixed-grid rankings.

Use the LR1080 wheel receipt, run materialize.py, and pass the resulting directory to geometry.py. Exact file hashes, logical release shapes and all geometry rows are preserved.
