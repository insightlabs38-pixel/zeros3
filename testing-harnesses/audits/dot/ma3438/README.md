# MA3438: remove the large old-tail buffer without changing bytes
Actual owner reopen restored the same journal and objects, passed
deep verification and retained an identical quarantine SHA-256.
At a 32 MiB tail, per-open cumulative allocation fell from 36.08
to 2.54 MB, and warm time 23.61→10.79 ms, all three paired runs
favorable. At 1 MiB: 3.57→2.55 MB; 4 KiB control unchanged.
Independent normal/race recovery and copy-read failure passed.

This only changes the copy buffer. Both variants still allocated
all 32 MiB on disk when the input journal occupied just 12 KiB.
MA3442 explores physical holes independently. MA3443 qualifies
streaming as a standalone fallback. No power-loss claim.
