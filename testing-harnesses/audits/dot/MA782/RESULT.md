# MA782: Native LZ4 journal blocks — exact but above decode budget

Same DF63 fixture matrix and framing charge as [MA779](../MA779/RESULT.md), using the already implemented ZeroS3 LZ4 predictor and decoder. Independently compressed blocks are exact raw fallback if not smaller. All reconstructed bytes and native replay states matched. No change to any live log.

| Compact history | Fast LZ4 framed size | Best standalone decode CPU / usual reopen CPU |
|---|---:|---:|
| Flat | 0.676–0.695 | 0.175 (256 KiB; ratio 0.679) |
| Grouped | 0.625–0.642 | 0.193 (64 KiB; ratio 0.642) |

Both provide >25% logical size savings, but the existing decoder did not clear 15% CPU in either native history. This is a substantial reduction in decode cost versus the DEFLATE screen, not evidence for a new journal format. A separate follow-up will attribute the cost of allocating unused sequence descriptions and copying output; only then consider directly measured compressed replay.
