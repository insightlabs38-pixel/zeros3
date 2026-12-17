# LR1186: peer payload size sensitivity is real, but traffic is unmeasured

Read actual signed v1 and v3 responses from pinned DF123/124 on ext4.
The generated distinct input got 1,005 different chunks in 1,005
references; the repeating input got four different chunks in 513
references. Both were 64 MiB objects. All compressed results decoded to
the exact original byte count and SHA-256. Eleven measured rounds per
setting, warm reused writer. Elapsed codec time alone, not signed WAN
request time. No engine or HTTP negotiation changes.

| Shape | Plain bytes | gzip level 1 | Median encode / decode | Level 1 serial crossover model |
|---|---:|---:|---:|---:|
| Distinct v1 | 94,020 | 39,927 | 0.619 / 0.509 ms | 383 Mbit/s |
| Repeated v1 | 48,600 | 722 | 0.020 / 0.042 ms | 6,124 Mbit/s |
| Mixed v3 | 285,355 | 81,889 | 1.541 / 1.068 ms | 624 Mbit/s |

Huffman-only had a higher modeled crossover on distinct v1 (419 Mbit/s)
but worse on mixed v3 (458 Mbit/s), and little benefit on repeats vs
level 1. Default compression was a worse crossover than level 1 in all
three cases. The highly repeated result cannot stand in for distinct
digests, and the model omits HTTP decompression changing the client's
declared-length/buffer path. Keep uncompressed default. Worth a future
paced signed test only for demonstrably slow peers or observed repeated
descriptors, with explicit receiver-read and header controls.
