# MA212: Preserve boundaries of logically stable V4 pages
Test old first-key cuts, with and without a lower fill requirement, before
changing any format or replacing full V4 generation proof. Compare exact
page-byte reuse to stock under append, insert, hot and scattered updates
and deletions. Measure final output bytes and per-page density, not just
reuse hit percentage. Keep old and new checkpoint readers/historical
payloads, and note that logical page identity is not shared disk extent.
Treat the alternate layout as research until practical net benefit.
