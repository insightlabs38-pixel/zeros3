# MA2660: bound native direct sync to its observed local file

The point client previously opened and scanned the current path after
discovery but before checking that it was the file it had statted. A source
that grew, shrank, or was replaced in that interval negotiated and sent
payload before the existing final mutation check refused publication.

This patch confirms the open file has the observed inode, size, and mtime,
then uses the existing bounded scanner. It leaves ordinary PutObject
fallback, digest verification at upload, and the final pre-commit path
check unchanged. It is not a filesystem snapshot: a same-inode rewrite
that preserves both size and mtime is outside this guarantee.

The signed stock control sent 4,204,784 bytes after growth, 4,152 bytes
after shrink, and 8,248 bytes after same-size replacement. The patched
controls issued no negotiation, upload, or commit and left the prior
destination bytes exact. Stable and empty sources each committed once.
Both focused repetitions and the targeted race run passed, including
the existing bounded scanner and signed directory/per-file parity checks.

Base engine: MA2658 `344741835c6bc6940fc14c92275758a88a195155`
Candidate engine: `db91d0684f2500bce042f2fb74552595056a100e`
Apply `point-preflight-scan.patch` with `patch --fuzz=0 -p1`.
The test and launcher are included. This standalone patch does not
regenerate the producer stamp; do that when composing the next sealed
engine. No whole-suite claim.
