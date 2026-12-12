# MA2112: the sealed J1 cursor holdout

On pinned DF81, issue ordinary object writes, save a valid cursor,
seal/checkpoint, append more, close, reopen, and validate the older
cursor through the native J1 path. All candidate cursor fields match
stock, including offsets and exact digests. Deep verification and
reopened object bytes also match. The journal is 39,680 B with 36,348 B
sealed. Seven alternating pairs, 30 cursor checks per arm.

| Block size | Stock allocation per check | Candidate |
|---|---:|---:|
| Forced 4 KiB | 3,169,706 B | 36,168 B |
| Default 16 MiB | 2,120,272 B | 47,040 B |

Default case elapsed median was 0.498→0.053 ms per check on this
small, reopened local store; all seven pairs improved. This is
a legacy J1 anchored-cursor result, not a general startup or
large journal throughput claim. MA2114 tests wide hash I/O separately.
No change to cursor compatibility or what the verifier reads.

The first run finished all 14 small-block timing rows before an
unrelated generic test helper could not handle the deliberately short
object payloads. Those timing rows are preserved in verified-4k-timing.log.
The corrected test checks whole exact objects, and
MA2112_SKIP_MEASURE_4K=1 rechecked both 4 KiB modes while collecting
only the previously unfinished default-width timing. Unset that variable
to reproduce the complete matrix in one run.
