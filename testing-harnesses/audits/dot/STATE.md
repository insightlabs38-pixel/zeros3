# ZeroS3 Dot research state

- MA53 ACTIVE, owner `88200f51a5ee7eb8806fccd0344d90cd`, lease through 2026-12-05T10:20:29Z, pin closed DF39.
- Verified six independent patches against native receipts. In the 1,024-inventory grouped CopyObject lane, scope alone cut allocation 602,328 to 97,238 B/op, time medians 1.95 to 1.40 ms across three pairs. Existing cold CLI cost probe uses only 4 KiB; retain broad large-request wins separately.
- Virtual native + isolated scale and posting read/write matrix preserved. Next check independent directory stream on actual verified extent files, then qualify the selected composition plus eviction/restore/short read controls.
