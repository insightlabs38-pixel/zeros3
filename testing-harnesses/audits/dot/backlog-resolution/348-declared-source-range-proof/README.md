# 348: Independent declared-source range proof cost
Owner DF147 exact zeros3.go de6605d6d733d87d1abbf3f839be305e9b36b86d. F42/source range proof. Native public Go PCG and NumPy PCG recipes generated 64 MiB each and matched their actual producer files byte for byte and full SHA-256. Test-only SHA-256 leaf tables, grouped 1024 digests per hash-bound page, root binds output length, width and page digests. Every requested block is regenerated and verified; all 128 random 4 KiB ranges match independent reads. Actual native stagePack and exact component decoding charge proof bytes (including native dictionaries). No new production format, no weakened whole proof, no claim that this is an authenticated proof without a independently verified root binding. No timing claim about the entire production GET path.
| leaf bytes | Go proof pack | NumPy proof pack | bytes regenerated for 524288 requested |
|---:|---:|---:|---:|
|4096|526052|526184|1048576|
|65536|33029|33164|8781824|
|262144|8452|8484|33816576|
|1048576|2308|2341|134217728|
Proof generation and metadata work are expensive compared with native generator alone. 4 KiB leaves add ~0.78% to original logical body, but dominate the cost of an otherwise tiny recipe; 64 KiB reduces this price at 16.7x generation amplification. Hold explicit range-authenticated source design; next step is a hybrid bounded proof/cache and trust contract, not automatic metadata. Reproduce with owner source and this test file; ZEROS3_BACKLOG_251_ROOT is the fixture directory containing producer79/generated. Tests use ordinary native Go compiler and local store.
