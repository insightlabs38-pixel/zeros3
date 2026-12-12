# LR727: plan the byte ranges the consumer actually reads

[AWS GetObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html) supports one contiguous range per GET. Its [S3 performance guidance](https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance-guidelines.html#optimizing-performance-guidelines-range) discusses concurrent range fetches. These facts do not imply that variable gaps can be merged for free: the larger covering range has a byte and cache-pressure cost.

[Jia et al., CETOFS (FAST '26)](https://www.usenix.org/system/files/fast26-jia.pdf) separates host and remote work for disaggregated NVMe and studies the network round-trip costs of overserialized operations. Its transport and server authority are not those of S3; do not transplant server authority or use its latency gains as ZeroS3 results.

ZeroS3 experiments:
- MA2374 changes only planned pipelined edges to match the verified record units already consumed by that reader. Control the actual pipeline path, aligned whole reads, and the same requests with one worker.
- MA2375 tests prefetch coalescing only across adjacent packs that have the same verified remote object identity and a page envelope safely below the existing prefetch cap. Compare separate objects and a too-small pressure gate. Do not widen verification, assume multi-range S3, or infer WAN behavior from the loopback endpoint.
