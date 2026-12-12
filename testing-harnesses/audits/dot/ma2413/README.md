# MA2413: multipart completion ETag scratch versus batching

On the pinned integrated DF84/85 source, the completion ETag decodes each part's hex MD5 into an allocated slice and writes it to the non-security S3 ETag digest. Compare reuse of a fixed decoding buffer and reuse plus batching aligned bytes into fewer hash writes. Keep exactly the original byte order, MD5/trailer format, malformed stored-tag errors, independent object verification, and publication behavior. Workloads range from one to 10,000 part metadata entries; synthetic ten-thousand-part metadata is **not** a 50 GiB real upload. Also exercise actual signed complete/replacement/single-PUT differentiation for both trials.


## Result

Both variants matched the stock ETag and stored-tag errors for zero through ten thousand synthetic part records, and six genuine signed completion, replacement and single-PUT distinction controls passed. At 10,000 records the median isolated routine went from 160,070 allocated bytes and 10,003 allocations to 69 bytes and three allocations. Fixed scratch alone took 425 versus 550 µs; batching took 361 µs. At 512 records the batched variant used 67 versus 8,259 allocated bytes and took 18.3 versus 26.8 µs. Even the one-tag control used one fewer allocation.

Retain fixed scratch plus 16-tag bounded batching for standalone qualification (MA2416). This does not measure or claim an improvement to full upload or completion latency, storage size, or independent checksum verification.
