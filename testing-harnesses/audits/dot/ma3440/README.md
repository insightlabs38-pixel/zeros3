# MA3440: a max-posting hint helps; a one-posting hint does not
With exactly the same bounded ranking in every arm, the max
of same-key length and posting lengths, capped at 1,024, cut
5.01→3.60 KB/query and 4.95→3.55 KB in two official curl base-ingest
 orders. Timer medians were 8.27→6.62 and 8.33→6.29 µs;
13 of 14 paired times and all allocation pairs favored it.
The first-posting shortcut saved only about 85 B/query and
timing was mixed. Both normal/race kept all 93 ordered identities
exact. This isolates a further allocation opportunity, but the
next cross-family dataset and long/small guard controls come
before recommending the max hint.
