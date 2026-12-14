# MA2883 — Price read buffer size after bounded metadata borrowing

Once run-open metadata is decoded in bounded borrowed views, the
existing 1 MiB buffered reader may be larger than needed. Compare
1 MiB, 256 KiB, 64 KiB, and 16 KiB limits only on the large-run
candidate. Count actual buffered-section file ReadAt calls and
charge full fresh-engine reopen. Preserve seek, CRC, exact typed
metadata, pack bytes, and signed ranges. Small run behavior and
physical formats remain untouched; this is a warm-OS comparison.
