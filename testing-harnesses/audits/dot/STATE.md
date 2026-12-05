# ZeroS3 Dot research state

- LR31 closed PROMISING, 2026-12-05T06:55:25Z; four complete primary sources, 3,931,216 predecessor comparisons, native offset stride-8 tested on exact scratch range and CAS prefetch. At 8,192 pieces fresh cached 4 KiB fell from 65,885 to 8,541 B/op; no format change or general adoption claim.
- Exact patch series and all controls in LR31. Previous MA44 08b0cae9af393c46a359e219eab261344140a04d had closed DF39 through row 81496; latest checked DF40 active at a1737afe4600721df8e3e77974698ddbb7596de2.
- Next MA45, contiguous DF39 rows 81497–82284, scoped windowed authority replay, range execution, cache ordering, streaming digest lifetime. See LR31/NEXT.md. No lease claimed for MA45 yet.
