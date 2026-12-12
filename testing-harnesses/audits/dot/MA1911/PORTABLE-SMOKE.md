# Portable similarity preparation verified

Fetched exact DF79 and audit publication
`d914cfade99bc008df4cb4d338adb19ac6757905` into a fresh shallow,
local bare checkout. The published script matched its saved bytes
and prepared `sketch --prepare-only` and `tombstone-io --prepare-only`
using zero-fuzz apply. Both pinned corpus digests passed.

- Exact sketch engine Git blob: `b7bb5df57a0be73063e75ce6e891d97b017c9467`.
- Exact tombstone I/O engine Git blob: `58eb9bfaa1b68c3faa8a1295374c7006d32177d4`.

This checked fresh preparation, not a duplicate run of the separately
saved native test and race qualifications. No remote ref moved.
