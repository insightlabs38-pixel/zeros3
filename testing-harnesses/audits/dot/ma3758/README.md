# MA3758: stable-root cost of fixing quiet FIFO retention

The exact clean MA3752 light probe added 8 B to each resident root
entry (40 to 48 B); the queue key remained 56 B. On 16,384
non-churning roots, the actual cache live heap rose from about
3.171 to 3.433 MB (+262 KB, about 8%). At 128 roots it rose from
23,928 to 25,976 B. These deltas include actual backing geometry,
not merely a struct-size multiplication.

Across all nine rotated native arms, identities and charge matched
and all warm lookup cases allocated zero. Broad 16k medians were
6.92 ms versus 6.74/7.11 ms per 131,072 probes; no transferable
time win. This pays stable heap for bounded queues under ordinary
churn. The first report parser failed after native receipts had
passed; all nine log and two executable hashes were independently
checked and only the report was regenerated.
