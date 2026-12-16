# MA4450: native physical late-span retention, not just Parquet byte counts
LR1066's original fixture files were temporary; regenerate only the signed
native inputs under the pinned reader, with per-file digests. For all six
localized/spread layout cases, upload original Parquet bytes, submit just
changed current files, verify exact signed bytes, and measure full store
logical/allocated bytes. Then prune histories and execute normal local GC
in the disposable fixture, reopen, and verify again. Use physical workspace
filesystem and label block measurements, not pricing or universal dedup.
