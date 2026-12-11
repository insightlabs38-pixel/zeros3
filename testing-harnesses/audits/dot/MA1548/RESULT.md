# MA1548: authentic release holdout keeps 16 KiB remote pages

Three interleaved paired trials with native-blocked nginx/jq release
tar bodies and raw Git/FFmpeg release archive packs. Verify actual
read-index kinds before running. All 3,072 signed responses exact
under 8 and 16 KiB pages. Raw proof and blocked payload verification
are unchanged. Warm repeats make no remote GETs in either arm.

| Cold shape | 16 KiB → 8 KiB source bytes | GETs |
|---|---:|---:|
| Native scattered 4 KiB | 1,294,336 → 1,105,920 | 59 → 63 |
| Native adjacent 64 KiB | 1,638,400 → 1,622,016 | 64 → 66 |
| Raw scattered 4 KiB | 1,409,024 → 1,351,680 | 64 → 64 |
| Raw adjacent 64 KiB | 5,849,088 → 5,775,360 | 78 → 79 |

For native cold 64 KiB, 8 KiB page wall ratios were 1.05/1.37/1.14
despite ~1% fewer remote bytes. Allocation did not consistently
drop, and wall controls showed substantial variation. Sparse-byte
benefit is real for this compressed shape (14.6%), but not broad
enough to justify changing the global default. Keep 16 KiB;
a conditional exact-read path would need separate cache-hit and
cold/wide-repeat protection.
