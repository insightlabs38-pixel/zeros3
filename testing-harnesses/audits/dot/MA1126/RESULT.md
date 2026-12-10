# MA1126: pack mutually exclusive SST quantities into a 20-byte row

The range replay needs a decoded byte length in block form and an entry count in record forms, never both. Replace the two 32-bit fields in the compact serving row with one form-scoped field. The parser, storage format, sparse position index, general cache accounting and serving authentication are unchanged. Four bytes per row save 64 KiB across the two 8,192-block fixtures.

At 3 MiB (786,432 B per-entry limit), both wide typed recipes and the narrow real LZ4HC control remained resident. Typed charged residency was 1,569,940 B and combined cache charge was 1,579,648 B. This confirms typed admission under a tighter cap; the wide generic wrappers do not fit this run's per-entry limit, and this is not a six-object mixed result or a throughput estimate. The [fresh fixture pins](raw/input-pins.txt) are separately recorded.

Normal and race verified 54 signed reads each and first/middle/tail/empty offsets with identical local read statistics, plus an explicit synthetic 96-block fixed-length control for the alternative form, Verify bypass, and strict producer identity. The [add-on](sst-row-union-after-ma1120.patch) reapplied with zero fuzz to tested MA1120 and reproduced exact source bytes. It is optional; seek proof on naturally more varied SST producers before widening use.
