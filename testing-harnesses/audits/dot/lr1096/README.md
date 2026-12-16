# LR1096: smaller Arrow input batches do not preserve append-friendly Vortex leaves
Write the same base and 256-row append with Vortex 0.97.0's Python writer using Arrow ReadBatchReader input batches of 512, 2,048, 4,096 and 8,192 rows. Each resulting file round-trips the same rows. Within each writer mode, every batch-size variant is byte-identical and still has 256 registered segments. Compact makes the files a few KiB smaller but both modes share only 176 whole registered segment bytes across the append.

This is a negative result about the current public Python writer controls, not a proof about customized Rust layout strategies. Prefer evaluating an explicit immutable base plus tail (LR1098) over tweaking Arrow ingestion batch size for these shapes.
