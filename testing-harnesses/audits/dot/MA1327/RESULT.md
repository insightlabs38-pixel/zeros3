# MA1327: reify only surviving checkpoint history during prune apply

Independent add-on to exact MA1315; no streaming or typed-frame
changes are required. The shared cursor reads and validates every
stored row. The removal path compares the exact decoded version ID,
retains digests for removed rows, and only builds full history
entries for survivors. The same live overlay, pending per-key
changes, precise retire list and wholesale fallback still apply.
Replay uses the same removal implementation as live application.

MA1323 preparation and MA1324 durable measurements are the evidence:
the 34,560-ID checkpoint applied with 36.91 → 26.37 MB allocated;
a wide-key control used 8.86 → 7.40 MB. All 24 native stores wrote
exact whole journals and reopened with identical histories and
current values. This is a persisted-history allocation improvement,
not a blanket timing or wire-format change.

Seven focused groups passed normally and with race detection:
exact preparation (including repeated records), replay, crash
boundaries, snapshot and restored-root retention, and producer
identity. Both Linux builds passed and producer keys are unchanged.
Exact source reconstruction is confirmed for the cumulative
DF69/70 patch and the additive patch on MA1315, with zero fuzz.
