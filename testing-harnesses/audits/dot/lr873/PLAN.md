# LR873 · Physical fragmentation of the real optimizer plan cache

LR872 prices 169 actual cache entries at 1,028,096 allocated bytes for
522,917 frame bytes. The forty-eight D entries alone contain only 4,896
bytes but take 196,608 bytes in separate files. Test compact *read-only*
containers at the existing cache admission points: group tiny D/E
frames, group all frames, and keep each file separate. Preserve each
compressed frame and its incumbent CRC/key check byte for byte.
Measure ext4 allocated bytes and actual digest equality after reopen.
No proposed ledger, new production format, or speed claim under a
read-only prototype. Before any engine design, quantify the cost of
repacking a segment after real cache churn, under equal budgets.
