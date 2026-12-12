# MA1946: Tail-first lookups regress whole native probe traffic

For a populated wide bucket, probe its last record or prefetch the
requested tail before falling back to binary search. This could win
when the target is usually at the end; none of the three held-out
native sketch traces exhibits that pattern enough to repay it.
Both alternatives return the exact same ordered results.

| 320-probe trace | Stock calls | Last-only calls | Tail bytes stock / speculative |
|---|---:|---:|---:|
| Compiler SSA | 79,775 | 87,535 | 7,930,911 / 14,064,508 |
| net/http | 74,635 | 80,692 | 7,016,076 / 12,077,255 |
| archive/compress/encoding | 66,879 | 72,800 | 6,758,060 / 10,986,814 |

Six rotated repeats. Speculative tail CPU worsened in all three
medians; last-only increased calls in all three. No change to the
binary-search path. Counters are file-reader operations, not media.
