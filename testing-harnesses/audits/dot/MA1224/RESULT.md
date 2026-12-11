# MA1224: qualified compact immutable stub-index rows

The independent DF69/70 patch retains the original verified wire and
dense integer payload starts, instead of a pointer-bearing row array.
Binary lookup returns the same row/digest bytes. Stored format,
producer keys, wire-based charge, cap and LRU policy are unchanged;
the existing parser assertions now call logical row accessors.

Seven scoped groups passed normally and with race, including 384
exact signed mixed/pair reads each under 64/128/512 KiB, ordinary
offload/recall, raw/DEFLATE/LZRC spans, parser and producer checks.
The paired 64 KiB controls retained a modeled 61,752 wire-plus-array
bytes for two indexes and still charged 60,424 wire bytes. Do not
interpret this as a process memory cap or a default-accounting fix.

Both Linux builds passed, with no ARM execution. Source and test
patches reapply with zero fuzz. MA1212's isolated kernel gains and
MA1218's mixed-cache attribution are separate from signed latency.
