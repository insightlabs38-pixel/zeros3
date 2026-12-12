# MA2355: exact bounded LZRC overlap copy, negative production selection

Compare stock A/A, doubling at length >=16, doubling >=32, and distance-1 word fill plus doubling. The existing boundary, length, state and block-integrity logic is unchanged. Exhaustive trusted copies covered all 37,128 positive distance/overlap-length pairs up to 273 and checked surrounding bytes. Every mode restored bytes and final probability/model state across 72 native streams (24 x 64 KiB each of nginx, zstd and a repeat-heavy control).

On nginx only 31,041 of 1,572,864 output bytes used the >=16 fallback, with ~1% change against the second stock. On zstd 46,917 bytes were eligible and CPU was within ~1%. In the nearly-all-overlap control doubling used 28–29% of stock decoder CPU. The control demonstrates mechanics, not a signed-read benefit. No candidate selected without an authentic high-overlap case.

Use the pinned DF82/83 and MA2328 fixture receipts, `bash ma2355/run.sh` and `python3 ma2355/analyze.py ma2355/raw/native.log`. Broader copy strategies and portability notes are in LR724.
