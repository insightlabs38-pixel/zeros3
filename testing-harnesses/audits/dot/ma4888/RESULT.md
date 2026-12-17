# MA4888: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---|
| owner-focus | 201,326,592 | compact + append sizing | n/a | n/a | 0.374 | 1.417 | 1.017 | controls |
| owner-focus | 201,326,592 | digit count | n/a | n/a | 0.450 | 1.235 | 0.820 | 1/6 / 1/6 / 1/6 |
| owner-focus | 738,197,504 | compact + append sizing | n/a | n/a | 1.164 | 4.064 | 2.686 | controls |
| owner-focus | 738,197,504 | digit count | n/a | n/a | 1.158 | 3.912 | 2.585 | 3/6 / 2/6 / 2/6 |
| owner-race | 201,326,592 | compact + append sizing | n/a | n/a | 0.493 | 15.572 | 9.427 | controls |
| owner-race | 201,326,592 | digit count | n/a | n/a | 0.527 | 17.445 | 10.168 | 0/6 / 1/6 / 1/6 |
| owner-race | 738,197,504 | compact + append sizing | n/a | n/a | 1.662 | 43.701 | 25.569 | controls |
| owner-race | 738,197,504 | digit count | n/a | n/a | 1.566 | 45.788 | 28.786 | 3/6 / 1/6 / 1/6 |

The condition is logical object bytes (192 and 704 MiB). Both controls
already use the same compact signed writer with exact Content-Length;
only their sizing count uses the existing append-to-stack scratch.
The 704 MiB descriptor had 11,264 references and 1,051,692 wire bytes.
Both lanes returned exact signed responses, and the counter confirmed
that only the requested alternate sizing pass changed. Focus accepted
schemas and race were sanity checks, not broad throughput sweeps.

**Hold existing sizing.** LR1184's isolated render gain did not clear
the signed workload. The larger ordinary case gained modestly on
median, but beat both controls only twice in six CPU/wall rounds; it
lost CPU and wall medians under race. Smaller race cases also regressed.
No patch to the MA4880 producer.
