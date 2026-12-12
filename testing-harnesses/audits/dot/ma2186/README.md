# MA2186: Retain a checked wire view of the remote read index

[RASK (FAST '26)](https://www.usenix.org/system/files/fast26-zhao.pdf) motivates pricing memory occupied by index metadata, not only keys on disk. This experiment does not import its tree or change ZeroS3's wire format. Keep the verified raw index and small start offsets; optionally cache sorted offsets or stride the starts. Every parse applies the same sortedness, size and tiling checks. Every hit/miss and exact payload sub-slice matches.

The native case is a 31-entry, 4,800-byte real offloaded-pack stub from an in-process endpoint. A 4,096-entry valid synthetic index is formed from real entry payloads for a separately scaled lookup. The reported owned backing includes the common test struct and raw buffer, not whole-process RSS or disk.

| View | Native owned backing | Native parse alloc | Native lookup wall | Scaled lookup wall |
| --- | ---: | ---: | ---: | ---: |
| Raw headers + starts | 0.819× | 0.191× | 0.724× | 0.781× |
| Add sorted offsets | 0.859× | 0.371× | 0.519× | 0.566× |
| Strided starts (8) | 0.802× | 0.112× | 0.885× | 1.019× |

Paired medians over seven trials; actual stock endpoint already read exact input bodies. The native parser/lookup experiment does not claim any end-to-end timing or change the LRU budget charge. Native signed controls should compare the first two simpler Pareto points and preserve the remote range/payload checks. Striding saves little more backing and discards the scaled lookup win.
