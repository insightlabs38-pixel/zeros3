# MA40 active: Zstd frame, table, and replay allocation audit

Baseline is closed DF38 (7a97e801e273) plus the measured LR28 core, without optional frame reuse. Read-only upstream ddc26fa7ab21 still marks DF39 active. Read through repZSReplayObserved (ends at DF38 line 74568); 74642 includes the adjacent record declarations but is not required for the primary section.

Isolated experiments: parser-owned decoded sequence scratch, append the reverse bitstream to its final block buffer, use the already-validated sequence tables for the parse proof only, and compact FSE inverse storage. Compare immutable/preinitialized predefined tables separately from row compaction. Retain independent replay, complete checks, and exact outputs.

Differential checkpoint: all six candidates and baseline produced identical receipts for six primary families in both model settings, two held-out Go net/http encodings in both settings, and six anchored suffix reads. Every FSE table candidate passed the independent predecessor oracle. Occupancy shows the compact inverse storage hypothesis applies to real streams; measured native CPU and operation allocations are still being paired.

Measured checkpoint: 60 separate native parse/replay processes complete. The four-change composition reduces nginx parse allocation by 16.2% modeled and 34.0% explicit with exact bytes. Fixed CPU is mixed for the composition; the already-read table reuse alone improved all five CPU pairs by a median 4.1% on the fixed mixed work, not a service result. Ranged replay ablation, tail lifetime and signed qualification pending.
