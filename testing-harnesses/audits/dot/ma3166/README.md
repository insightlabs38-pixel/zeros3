# MA3166 — document the scrub cursor and scan budgets

Documentation-only patch against the exact DF95/96 operations guide
(blob `de5f5fbab4ce3d1c919e4d284bf084c8b00271fc`). The guide previously
described Verify, Doctor and Stats but did not explain physical Scrub.

Current CLI source and native MA3137/MA3150/MA3153 establish the
reported-budget, repair cap, and mutable-inventory distinction.
This adds bounded-pass examples and explains why `last`, not `next`,
is the cursor, and why a fixed inventory requires quiescing writers
and maintenance or using a quiescent copy. The patch applied and
reversed with zero fuzz, restoring the exact original Markdown.
The owner's documentation is not modified by publishing the patch here.
