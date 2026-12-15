# MA3818: verified streaming Git root identity

Native Git's independent 13 IDs, resolved types/stats, per-object replay
and exact compressed ReaderAt work agree in normal and race for REF,
OFS and no-delta packs. The trial never skipped validation or either
existing inflate; leaf plaintext went to its object hash without
being retained as a full byte slice.

For no deltas, all 13 roots (16.07 MB plaintext) streamed, allocation
16.45 MB to 0.277 MB, 7/7 pairs lower; median elapsed 0.617x, 6/7
wins in this source-family fixture. OFS streamed only four roots
(135 KB), allocation 16.20 to 16.06 MB. REF streamed none; its time
was not better. Keep the clean candidate no-delta-only (MA3848)
and leave the actual delta loop intact. MA3820 is independent C history.
