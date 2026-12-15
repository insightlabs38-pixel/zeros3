# MA3453: size bulk scratch by the already-validated aggregate
Both bulk upload and fetch allocate 256 KiB even when the complete
signed frame contains only a few logical bytes. The frame reader
already requires sum-of-records not to exceed the validated total
before it slices scratch. Use min(256 KiB, total) on those two paths.
Keep the checks and error/delivery order unchanged. Price real
signed tiny/middle/mixed/maximum transfers, retaining the sealed
binary identity/descriptor improvements in both arms. Verify bound
errors before indexing the smaller buffer and unchanged wire bytes.
