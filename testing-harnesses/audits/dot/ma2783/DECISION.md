# Try useful hot copies before materializing all colder alternatives

Stock CAS reads compute every alternate location before reading
the first record. Across multiple levels, yielding hot candidates
in level order can stop after a successful verified record.
For the rest, collect and stable-sort as before, preserving
hot-before-loose-before-warmer/cold behavior, skips and retry path.
Single-level stores keep the eager path. No physical SHA check is
removed. Lower unused indexes are no longer incidentally visited
on a successful read; verification still independently scans them.

The 200,000-case hosted ordering model includes skipped copies,
unavailable records and the loose fallback. Native cohorts must
compare exact packed bytes and absent digests, not just locators,
using large and authentic archive inputs and point hit/miss mixes.
Count visited levels separately from timings so atomic counters do
not bias measured speed. Reject an ordinary miss/hit regression or
a loss of ordering equivalence. Keep diagnostic code separate.
