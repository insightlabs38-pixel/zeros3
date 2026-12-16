# MA4140: the large Zstd SST allocation came from short-frame reserves

The validated original 6,059-byte RocksDB SST contains three actual
modeled Zstd frames, decoded sizes 5,243 / 3,893 / 2,505 bytes.
Each ordinary and race replay geometry row matched. The stock
position ring takes 2 MiB for each frame, while the replay variant
fits 16–32 KiB without changing the original hash width. The prior
history reserve is about 0.53 MB per frame; the bounded variant
uses the full proven frame size. Reader buffering is an independent
third factor and is changed only for an in-memory reader.

| Stock / variant | Median Zstd SST batch allocated | Median elapsed | Paired elapsed wins |
|---|---:|---:|---:|
| Stock | 80.55 MB | 17.05 ms | — |
| History cap | 65.14 MB | 13.18 ms | 4/5 |
| Position ring | 20.37 MB | 7.29 ms | 5/5 |
| Unit reader | 78.66 MB | 18.77 ms | 0/5 |
| All three | 3.08 MB | 3.01 ms | 5/5 |

Five exact native Parquet/SST fixtures and the same two clean
fallbacks, independently verified normal/race. Source charge and
replay bytes match. The 30-request batch is not a p95 or absolute
serving estimate. [MA4144](../ma4144/PLAN.md) tests independent
short and long complete frames before [MA4160](../ma4160/PLAN.md)
considers the isolated history and ring factors. No persistent wire,
restart policy, or default change from this screen.
