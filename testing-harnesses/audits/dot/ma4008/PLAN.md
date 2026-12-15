# MA4008: pack managed sorted runs into one ephemeral file

Independently test the LR962 descriptor hypothesis on pristine
DF110/111. Keep every generated run byte, merge comparator,
cursor limit, per-cursor buffer, and scratch payload algorithm
unchanged. Use bounded sections of one run file rather than one
file per run. Compare stock and packed bytes and stable final
digest, exact merge FD high-water, section truncation and cleanup,
small no-spill and wider multi-run cases, and the existing
managed lifecycle. A descriptor gain is not a memory, physical
I/O, or speed claim; per-run read-ahead can change.
