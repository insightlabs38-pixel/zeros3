# MA1237: overlap multipart hashing when the destination key is known

**Outcome: advance to an independent physical-pack holdout.** Both arms use fixed-length signed ReaderAt requests, a four-request cap, and identical completion and readback. The only change is when a signed part is released relative to the remaining hashes. Four alternating-order pairs on the same pinned real-archive composite as MA1234; 98,439,710 exact bytes in six parts per completed object. Every arm actually reached four concurrent round trips, declared the same payload bytes, and read 196,879,420 source bytes. Full readback digest `d07ba508e149489579e14ff08e36bbe92455b07fd0257c204a7b91a1406458c9`.

| Median | Precompute all | Release as ready |
|---|---:|---:|
| First part dispatch | 132 ms | 23 ms |
| All hashes ready | 131 ms | 188 ms |
| Through completion | 871 ms | 449 ms |
| Whole-process allocated bytes | 124.2 MB | 119.4 MB |

The candidate began dispatch earlier in every pair, even though the last hash completed later in every pair. Paired completion ratios were 0.357, 0.399, 0.863 and 0.822. Two stock runs were much slower; don't infer a general 49% speed gain from the medians. The localhost origin shares the process and no production keys, retries or failure modes were tested. Unlike a known pack key, a digest-named bundle cannot start the same way before its whole digest is known. The mandatory post-upload readback does not move.
