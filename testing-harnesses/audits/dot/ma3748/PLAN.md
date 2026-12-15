# MA3748: one-read namespace checkpoint verification laboratory

Open currently hashes the complete namespace generation, then reads the
object/history pages again for CRC, ordering and every payload. The prior
device-hint work did not establish a cold disk lane. This experiment
isolates logical read duplication and CPU with the actual sealed
generation bytes, not OS cold timing.

Compare stock exact verification to two one-read routes: a serial checked
page stream, and bounded slabs that hash bytes once in file order before
parallel validation of checked windows. Include gaps, metadata and the
full file SHA; require all existing row, bucket, page CRC and key checks.
Bound read slabs to ~1 MiB except a single necessary legal page. Use
zero page-cache warming in all arms to isolate verification; do not
change adoption, journal checks, seeding, reopen or the persistent format.
An integration patch needs separate adoption/replay parity and pricing.
