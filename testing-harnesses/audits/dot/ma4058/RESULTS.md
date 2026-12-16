# MA4058: narrower native model windows trade sparse reads against dense

The MA4072 retry verified actual ext4 fixture stores and 27 committed
BF16 child recipes across three widths and three proven sample families.
All 360 signed whole/range replies per pass matched, plus ordinary
synchronous reads that were measured. Ordinary/race source bytes
and allocated file blocks agreed exactly. The same format field is
reused; there is no new recipe tag.

| Width | Qwen edge / scatter / dense | Smol edge / scatter / dense | OLMo edge / scatter / dense |
|---|---|---|---|
| 16 KiB | 0.482× / 0.639× / 0.881× | 0.626× / 0.599× / 1.000× | 0.595× / 0.562× / 1.104× |
| 64 KiB | 0.630× / 0.727× / 0.838× | 0.768× / 0.742× / 1.036× | 0.604× / 0.651× / 0.977× |
| 256 KiB | 1.000× / 1.000× / 1.000× | 1.000× / 1.000× / 1.000× | 1.000× / 1.000× / 1.000× |

Ratios compare codec-source byte totals, not elapsed time or disk
transfer. Each retained **1,593,344 B** of ext4 blocks after reclaim
irrespective of width. The 16 KiB OLMo scatter batch fell from
3,670,506 to 2,064,009 source bytes, but dense rose 10.4%.
64 KiB is the more balanced width here; it still raises Smol dense
3.6%. No default change. Repeat on longer BF16/F32 tensors and wide
reads (MA4098), and quantify same-request reloads (MA4096) before
attributing overread to any cache opportunity. Exact tables are in
[the retained summary](../ma4072/receipt-summary.txt).
