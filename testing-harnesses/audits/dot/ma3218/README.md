# MA3218: Actually published wide multipart rosters survive reopen

A signed client created 129 dense and 257 sparse part positions and
replaced four real parts in each upload before an orderly store close.
After reopening the journal, all positions remained visible in the
same order, exact last-modified/size/ETag, including incomplete upload
traversal at 11 parts per page, explicit tail controls and wide pages.

Per lane, 36 dense and 48 sparse signed pages matched the compiled
stock selector and before/after raw XML: 168 responses each in
normal and race, 336 total, on 386 genuinely published part slots.
This closes the wide-restart coverage gap in the earlier short
fixture and complements the separate MA3214 timing test. It is not a
power-loss or crash-cut test and makes no timing claim.
