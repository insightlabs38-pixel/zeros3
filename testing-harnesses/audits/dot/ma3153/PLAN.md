# MA3153 — exercise the current scrub cursor across ordinary pack publication

Select three freshly built packs by their verified content names, publish
the middle and last, and scan only the first published pack. Publish the
older-sorting identity with no other changes. Compare the next native
scrub, the sum of reported assignments and an independent full reread.
Then compare an upper-sorting append and a stable scan.

This is a real maintenance-coverage test of existing, intentionally
position-based semantics. Neither scan verifies a false pack; it only
does not claim a frozen cohort. No production cursor, response, on-disk
format, directory lease or verification code changes. This experiment
does not mutate source data or target a deployed server.
