# MA1898: Reject default authority-body parallelism under shared runtime load

DF79 on edited Go standard-library tar data, real authority migration
and pack reclaim. Both arms reuse output scratch. The candidate merely
runs up to two separately verified authority bodies at once. Fixed
starts at 0 and 120 ms; two signed clients submit all departures at
absolute 1.3 ms spacing. Four rotated pairs per layout, 5,120 exact
signed readbacks and 32 matching full Verify reports.

| Layout | Total Verify work, serial→two workers | Scheduled foreground p95 | In-handler foreground p95 |
|---|---:|---:|---:|
| 28 small bodies | 57.03→47.78 ms | 1.92→13.30 ms | 1.15→1.48 ms |
| 20 wide bodies | 125.53→75.15 ms | 1.66→12.77 ms | 0.20→0.16 ms |

Scheduled p95 rose in every pair on both lanes. The initial MA1894
pilot was not qualified because one arm missed the prespecified overlap
minimum despite exact read bytes; the holdout increased departure density
and retained the same overlap gate. Wall-time-only MA1890 is not grounds
to change the default. The serial MA1889 scratch patch is unaffected.
A separate-process offline worker budget remains a distinct question.
