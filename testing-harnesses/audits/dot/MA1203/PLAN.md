# MA1203: instrument signed native page fills with the fixed slot frame

Compare MA1197's exact write-frame path against incumbent under
parallel signed whole reads and 4 KiB revisits, with a persisted cache
and with disk cache disabled. Use official release archives and six
alternating pairs, inspect CPU/wall/allocation and before/after Go
stack residency as secondary signals (not peak), and assert exact signed source bytes.
Record per-phase remote bytes, GET/writes and settle before restarts.
