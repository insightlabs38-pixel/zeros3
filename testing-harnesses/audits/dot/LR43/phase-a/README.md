# LR43 phase A: an unretainable decoded window

Native DF39 executable, 16 windows, two exact 128-byte reads per window.
At 256 KiB decoded-cache budget, stock decoded 262,144 output bytes on 16 misses,
kept zero of them, and read 2,359,426 logical body bytes in 32 calls. The fit
gate decoded zero full windows and read 2,097,282 body bytes in the same 32
calls, matching cache-off on bytes. At 1 MiB, admission and bytes are unchanged.
Each read is compared to the exact source archive. These are logical API I/O
bytes, not physical disk I/O or an elapsed-time claim.

The guard is the same size limit used by insertion. This does not yet establish
the concurrency tradeoff: oversized fills previously could still serve waiting
readers through singleflight. Compare simultaneous readers before recommending
deployment. A short tail can still fit and must retain old behavior.
Eleven primary full texts opened; timings, decoder interactions, pressure and
explicit fill-cost controls remain in progress. The code in this snapshot is
research scaffolding; the independently useful fit hunk is named separately.
