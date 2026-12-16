# MA4230: client-version overlap reduces the native tail-layout gain

The 16,376-byte body-tail boundary versus End-64 saves
49,160/49,064 stored-source bytes for DuckDB 2.0.1 with parsed reuse off,
on 192/768-column fixtures. It saves 49,160/49,104 with parsed reuse
enabled. For 1.4.2 and its disjoint follow-up, the matching savings
are 65,552/65,456 off and 65,552/65,496 enabled. The overlap costs about
16 KiB of the older client's gain; it does not eliminate it.

With prefetch off, the candidate stays flat on the first fixture and
adds 96 or 56 bytes on the second. The wider fixture adds one external
component and 4 KiB allocated ext4; the smaller one adds neither.
48 exact request pairs per lane, replayed as native ranges and again
as signed GETs with byte equality, plus whole reads. Stored-source
bytes count engine demand; these are not HTTP client traces, disk
fetches, or time. The exact client trace origins are LR1012 and LR1018.
No universal footer default based on these shapes.

The first race attempt was discarded: two sample counters included a
signed handler's late cleanup. [The corrected lane](RACE-RETRY.md)
separates native metering and signed verification, preserves the
original ordinary receipt, and matches all 48 ordinary source rows.
It also reproduces all 16 MA4222 rows for the older client shape.
