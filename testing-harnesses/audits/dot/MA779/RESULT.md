# MA779: Independent DEFLATE journal blocks — HOLD

Exact DF63, four native test stores. Read actual flat/grouped compact and JSON logs, compressed only copies, verified exact byte recovery and exact unchanged native replay state. 64 KiB, 256 KiB and 1 MiB blocks, charged 64-byte stream overhead plus 64 bytes for each block. Seven counterbalanced CPU pairs, three decodes or ordinary checkpoint-free warm reopen operations per arm.

| Journal | Fast DEFLATE size vs raw | Standalone decode CPU / native reopen CPU |
|---|---:|---:|
| Flat compact inserts | 0.553–0.557 | 0.349–0.371 |
| Flat compact history | 0.648–0.653 | 0.437–0.477 |
| Grouped compact history | 0.589–0.592 | 0.438–0.526 |
| Flat JSON history | 0.301–0.306 | 0.579–0.644 |

The flat/grouped history size wins clear 25%, but decode alone costs much more than the 15% gate. Huffman-only blocks were larger and were not faster on these receipts. No full compressed-replay result, cold-media benchmark, or change to a live file. Test the already available native LZ4 frontend separately rather than assuming this ratio warrants a new format.
