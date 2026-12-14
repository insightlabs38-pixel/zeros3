# MA3125 · Does new background-read isolation also protect compiled programs?

DF96 prevents optimizer reads from admitting serving chunks. The same
background reader still sets the shared XD program cache and its
sequential-scan and ghost history. Measure real byte-exact whole
background reads of XD and segmented windowed bodies at the serving
default and a small explicit cache.

Compare current behavior, borrowing only already compiled entries
without changing their recency or admission history, and disabling
background program reuse. Keep proof/verify readers untouched. Track
cache membership, admissions, foreground exact reads and fallback
cost separately. Decide only on measured serving impact and background
work, not cache counters alone.
