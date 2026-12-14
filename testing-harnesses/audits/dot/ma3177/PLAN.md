# MA3177 · Clean retained-version lookup patch and concurrency qualification

Remove MA3173's selectors and deterministic barrier. Keep only the
generation pin, existing overlay precedence and full checked decoder
on the signed retained-version path. A fresh real namespace case
concurrently serves old versions while a writer overwrites the same
key and independently consolidates. Verify every old descriptor against
its exact signed pre-write response and the new current version after
completion. Run the version/restore regression and race lanes; require
both Linux builds and an exact zero-fuzz reapply. This remains an
audit artifact, not a deployment or throughput claim.
