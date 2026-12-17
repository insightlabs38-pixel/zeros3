# LR1190: paired signed measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---|
| probe | 100 | buffered controls | n/a | 229,547 | 2.949 | 12.226 | 24.320 | controls |
| probe | 100 | raw unknown length | n/a | 229,547 | 2.651 | 12.292 | 23.907 | 1/4 / 2/4 / 2/4 |
| probe | 100 | gzip automatic decode | n/a | 97,571 | 4.348 | 25.378 | 23.443 | 0/4 / 0/4 / 1/4 |
| probe | 400 | buffered controls | n/a | 229,547 | 2.974 | 5.187 | 7.522 | controls |
| probe | 400 | raw unknown length | n/a | 229,547 | 3.206 | 6.016 | 8.152 | 1/4 / 0/4 / 1/4 |
| probe | 400 | gzip automatic decode | n/a | 97,571 | 4.340 | 11.244 | 9.872 | 0/4 / 0/4 / 1/4 |
| probe | 1,000 | buffered controls | n/a | 229,547 | 2.987 | 3.689 | 4.735 | controls |
| probe | 1,000 | raw unknown length | n/a | 229,547 | 2.665 | 4.159 | 4.512 | 2/4 / 1/4 / 2/4 |
| probe | 1,000 | gzip automatic decode | n/a | 97,571 | 3.781 | 8.256 | 7.498 | 0/4 / 0/4 / 0/4 |

All 2,451 chunk references were unique in three independently ingested,
distinct objects. Every signed reply decoded byte-for-byte, and the
existing bounded reader rejected one byte below the raw size with the
same error classification in all three transport modes. Rates are
paced loopback settings, not measured WAN.

The repeated-key win from LR1188 did not carry: gzip shrank the native
body from 229,547 to 97,571 bytes, but at 100 Mbit/s won wall in only
one of four rounds and CPU in none. At 400/1,000 Mbit/s the CPU and wall
picture was worse. No general gzip recommendation. Both experiments
used a reusable [Go sync.Pool](https://pkg.go.dev/sync#Pool), but force
GC between samples, so they do not guarantee the writer survived.
Check a guaranteed warm writer separately before attributing every
CPU/memory difference to the encoding itself.
