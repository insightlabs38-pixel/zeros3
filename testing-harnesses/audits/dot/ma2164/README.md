# MA2164: Nested CRC reuse inside complete grouped frame encoding

Start from the exact-size fused writer in MA2151. Reuse the nested CRC invariant only for an internally generated payload of at least 8 KiB, per LR690's irregular-length control. All complete frames and both original checksums match. This is the full in-memory record framing loop, not durable publication.

| Complete frame | Allocation | Paired CPU | Paired wall |
| ---: | ---: | ---: | ---: |
| 16,961 B | 1.000× | 0.931× | 0.932× |
| 33,857 B | 1.000× | 0.965× | 0.965× |
| 135,233 B | 1.000× | 0.922× | 0.922× |
| 1,122,066 B | 1.000× | 0.891× | 0.894× |

Seven paired repetitions; small/representation fallbacks use the existing hardware CRC. The complete write-loop gain is much smaller than LR688's standalone CRC speedup, and alloc is unchanged. In light of MA2156's durable cost profile and the extra polynomial machinery, preserve as an experimental lead rather than selecting it as a default. To reproduce, run the MA2151 generator first on the pinned engine, then this generator and its comparison test.
