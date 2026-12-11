# MA1483: sustained burst pressure with 64 resident contexts

Retest bursts with a prefilled 64-entry resident cache and changing sets of up to 131 burst keys. Four policies, three rotated brackets per tape, 110,592 dictionary requests verified byte-for-byte (64-entry resident and 128-entry ghost invariants enforced). Two native pack images exercise distinct full layout proof sizes. MB counts include both dictionary data and validated file-layer layout reads, not physical disk traffic.

| 3,072-request tape | Stock FIFO | Full-only two-touch FIFO | Guarded probation |
|---|---:|---:|---:|
| Repeated serial burst | 24.73 MB | 45.74 MB | 24.73 MB |
| Three contexts interleaved | 69.19 MB | 134.65 MB | 69.19 MB |
| Bursts mixed with revisits | 34.59 MB | 58.08 MB | 34.94 MB |

This reproduces the LR507 burst concern on real pack files and makes the cap tradeoff concrete. Buffering recent first-touch values preserves immediate repeats without weakening validation. It does not undo MA1481's adverse 65-context loop comparison. Keep the strategy experimental, not a default. A future policy should use an actual traffic profile and separately qualify pressure on the global lock. Apply the test-only engine diff and add the fixture test at DF71/72.
