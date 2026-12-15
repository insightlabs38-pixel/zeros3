# MA3904: physically sort only known whole CAR decode prefetch sets
MA3886 witnessed 66 native read calls for 66 verified packed CAR
records in dense materialization despite contiguous records being
available in that pack. Sparse CAR offers essentially no coalescing
opportunity. Price the existing physical-set scheduler for the
already-known 32-record whole CAR decode batch, without widening
any record. Preserve batch membership and byte emission order.
Compare unchanged sparse and warm controls, exact selected records,
actual read calls, stored bytes/replay, and TAR as negative control.
End-to-end signed throughput and production policy remain gated.
