# MA4820: batch-free snapshot show serialization, standalone

The current server validates the snapshot, materializes rows,
then marshals the entire show response as one byte buffer. Keep
whole descriptor validation as-is; try avoiding only the output
buffer by writing the exact canonical summary and primitive
rows through a bounded buffer. Check exact body bytes including
HTML escapes and Unicode, no-row behavior, invalid summary
before any output, and writer errors. A typed row has no
application marshal error with today's field types. Do not assume
that for a future schema. Compare warm native allocation and CPU
at 40k and 150k with identical SHA/write sink, normal/race.
No production change or claims about full restore or server RSS.
