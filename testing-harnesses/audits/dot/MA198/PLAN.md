# MA198: Bound scratch while reopening persisted locator metadata

Decode existing on-disk metadata incrementally with the buffered reader's
own memory, keeping every checksum, sorted fingerprint, bucket boundary and
pack identity validation. Check bounds before slicing, and keep the checksum
failure precedence. Size the pack descriptor array once. Do not change
the writer, format, run counters, fallback behavior, or resident layout.

Compare 8/32/64/256/1024 KiB reader windows separately. Compare exact
binaries in actual ext4 stores with 128K and 1M rows, as well as the raw
phase, and calibrate the small case against an A/A control. Gate selection
on native regression/race, exact positive reads and total bytes allocated.
