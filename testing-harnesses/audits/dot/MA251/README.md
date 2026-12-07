# MA251 complete: capture three mutable inspect root sets together

**Selected scoped diagnostic correctness fix.** Reuse the store mutex and immutable namespace views already used by online maintenance, without sharing maintenance state. Capture current objects, history, and multipart pointers while taking one lock; decode the views outside it. Release generations before the file scan. The diagnostic still verifies every manifest as before and scans durable snapshot descriptors separately. No maintenance, garbage-collection, write-commit, format, or wire changes.

| Normal native transition with unchanged inspected target | Before | Stock mid-scan | Captured mid-scan | After |
|---|---:|---:|---:|---:|
| Neighbor current → retained history via overwrite | 2 | 3 | 2 | 2 |
| Neighbor multipart → current via completion | 2 | 1 | 2 | 2 |

Deterministic tests use actual committed Store transitions, not fabricated root counts. Stable comparisons over 256 logical keys and 342 distinct digests matched every root. Selected median wall 2.83 ms, baseline 2.44 ms and stock A/A 3.12 ms, so no speed claim. Exact candidate passed 27 native and 12 race tests, standalone build and vet.

This does not pin the snapshot descriptor directory, and still follows existing best-effort manifest error handling. No claim of full atomicity. Do not broaden the guard into destructive GC or assume matching endpoint filenames alone prove one catalog version.
