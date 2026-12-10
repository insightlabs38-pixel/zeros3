# MA990: remove an unnecessary copy of the entire normalized executable

Pinned integrated DF65/DF66. Compare serializing the normalized image and roster to the same file/hash in two writes against appending the roster to an exact-sized image first; independently try exact unit roster preallocation. All 32 native constructions/restorations on current Go ELF and cross-built Windows PE bytes match the original image, canonical hash, native representation ID, and size.

| Fixture | Mechanism | Allocated bytes | CPU | Wall |
|---|---|---:|---:|---:|
| go-linux | split writes | 0.768 | 0.898 | 0.913 |
| go-linux | presize roster | 0.996 | 1.039 | 1.034 |
| go-linux | both | 0.764 | 1.022 | 1.032 |
| gofmt-windows.exe | split writes | 0.779 | 0.783 | 0.857 |
| gofmt-windows.exe | presize roster | 0.997 | 0.815 | 0.851 |
| gofmt-windows.exe | both | 0.776 | 0.832 | 0.885 |

Split writes remove about 22–23% of allocated bytes on both without changing any executable-analysis rule. Additional roster presizing saves under 0.5% and performance becomes mixed on the stacked ELF case. Keep only the small split-write mechanism for independent qualification. No new file format, upload default or supported-executable claim.
