# MA4634: bounded signed manifest batches with actual packed records

MA4608 bounded loose materialization but deferred every packed path.
Compare that route with a narrow lab admission path for verified indexed
records. Use the same immutable snapshot for location and read; bound
stored and decoded bytes before materializing. Retain the bounded loose
option and existing signed point fallback, including absent and overlarge loose controls. Add a direct
indexed-over-budget control for every native packed manifest; records
above the native inline-manifest limit remain loose. This does not add a production route or relax
retirement, integrity, or per-request caps.
