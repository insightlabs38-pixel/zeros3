# MA4006: direct first spill removes the scratch round trip

All five normal and race shapes matched exact run bytes, stable
record order and cleanup. Actual managed DEX/CLR lifecycle also
passed in both modes, plus the standalone spill control.
Median process counters from just the spill-crossing Append:

| Record shape | Already staged bytes | Read bytes removed | Write bytes removed | Read syscalls stock → direct |
|---|---:|---:|---:|---:|
| 120 KiB | 2,088,960 | ~2,089,000 | 2,088,960 | 19 → 2 |
| 6 B | 116,508 | ~116,500 | 116,508 | 19,420 → 2 |
| 900 B | 1,990,800 | ~1,990,800 | 1,990,800 | 2,214 → 2 |

The final staged run stream was identical. No-spill and zero
payload controls removed no meaningful traffic. Counts are
Linux process read/write accounting, including probe overhead,
not device I/O. Timing varied even on the unchanged no-spill
path, so do not claim a wall-clock win. MA4036 is the clean
standalone port; no additional memory policy or packed run file.
