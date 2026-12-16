# MA4302: strict contiguous manifest merges miss, but small gaps may pay

On 512-object exact signed pages from real dense, physically interleaved,
and unique-payload fixtures, map uncached manifest records to actual
sealed pack spans. Enumerate namespace order vs physical order inside
8/32/64/512-row lookahead windows, both cold and with 64 verified
manifest-cache hits. 96 ordinary and 96 race cases reached exact
signed response, expected cache membership and sealed placement.

With strictly contiguous reads, **no placement merged any records**:
all 512 cold or 448 partly cached metadata fetches remained separate.
At a 4 KiB allowed gap and physical windows of 64, modeled cold
dense calls fall 512→8 but bytes rise 51,712→172,672. Interleaved
512→96 calls and 51,712→153,216 bytes. Gappy unique payloads
don't merge. These model absolute prices of **240 B** per avoided
call (dense) and **244 B** (interleaved), not disk or wall time.

The incumbent coalesced reader accepts only contiguous records.
Do not introduce broad overread or depart from per-record verification
based on this census. A narrow experimental next step may be warranted
if it retains independent validation, a much smaller gap ceiling,
and measured actual read calls/bytes and CPU at bounded heap.
