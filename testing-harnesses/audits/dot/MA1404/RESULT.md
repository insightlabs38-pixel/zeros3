# MA1404: attribute stock offline repack time before changing proof code

Instrument unchanged DF71/72 ordinary repack around marking, staging, and pack verification. Three cloned runs each of short-text, large compressible and large raw records, with native writes, deep verify and exact sampled bodies. This profiles warm local fixtures; the timed intervals do not represent every part of the operation.

| Fixture | Median whole repack | Mark | Staging | Pack verification |
|---|---:|---:|---:|---:|
| Short text, one output | 268 ms | 6.5 ms | 183 ms | 26.6 ms (~10%) |
| Large text, three outputs | 331 ms | 0.8 ms | 197 ms | 78.7 ms (~24%) |
| Large raw, three outputs | 117 ms | 0.8 ms | 50.0 ms | 41.4 ms (~35%) |

Proof is material on the larger cases, but cannot be eliminated based on runtime proportions. The next candidates preserve the independent layout, digest and decoded-byte checks and target scratch copies, duplicate materialisation or bounded per-pack parallelism. [Advancing Data Integrity in Linux, FAST ’26](https://www.usenix.org/conference/fast26/presentation/gupta) is useful hardware-layer context, not a substitute for ZeroS3's application-level pack validation.
