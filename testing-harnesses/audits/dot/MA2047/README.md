# MA2047: actual packed demand geometry behind signed reads
Pinned DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Real curl and zstd release histories; old versions promoted with the
supported restore operation and left physically remote. Fresh 1 MiB
memory-cache runs; persistent cache disabled. 86 exact signed reads
across scattered 4 KiB, clustered 64 KiB, and whole objects.

Records cached packed-body demand spans, not service private data
or speculative HTTP requests. Ordinal storage keys are local to
each lane. Native backend GET and payload totals are separately
recorded. Use LR664 to replay page geometries; don't infer remote
wire directly from the logical S3 Range header.

Replay the temporary generator and LR642 fixture at the pinned
engine with the LR631 archives. Run TestMA2047RecordActualPackedDemandGeometry.
