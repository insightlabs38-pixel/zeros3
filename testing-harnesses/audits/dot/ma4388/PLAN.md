# MA4388: bound reference-fold scratch on physical placement scans

The newer tier observer re-walks cached authority closures per
logical root. Keep that semantic, including callback order and
seen-per-root duplicate removal; try clearing and reusing the
seen-set in the same scan, dropping any >4,096-entry outlier.
Use the exact engine folder over varied synthetic fan-in graphs.
Measure allocation and CPU; do not skip any per-root observation
or read/auth checks or infer end-to-end maintenance latency.
