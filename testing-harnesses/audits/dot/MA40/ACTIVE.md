# MA40 active: Zstd frame, table, and replay allocation audit

Baseline is closed DF38 (7a97e801e273) plus the measured LR28 core, without optional frame reuse. Read-only upstream ddc26fa7ab21 still marks DF39 active. Read through repZSReplayObserved (ends at DF38 line 74568); 74642 includes the adjacent record declarations but is not required for the primary section.

Isolated experiments: parser-owned decoded sequence scratch, append the reverse bitstream to its final block buffer, use the already-validated sequence tables for the parse proof only, and compact FSE inverse storage. Compare immutable/preinitialized predefined tables separately from row compaction. Retain independent replay, complete checks, and exact outputs.
