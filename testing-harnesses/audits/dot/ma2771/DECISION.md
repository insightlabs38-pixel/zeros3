# Qualify the exact seal reload allocation change

Seal the combined MA2764/MA2769 sizing and byte-buffer reuse only
within agReloadLocked. agOpenGroup and agReadSeal callers outside
that reload keep stock allocation behavior and all checks. There
is no persistent scratch and no new wire format. Input buffer size
is capped at 512 KiB and the entry hint at 8,192.

Check all three native file/digest controls incl. the default
56K short-frame fixture; exact signed separate-reader view and
reopened objects, grouped lifecycle/mixed/online/cross-process,
race, and both Linux builds. Official source markers only; do not
add to the MA2770 bundle without a separate controlled overlay.
