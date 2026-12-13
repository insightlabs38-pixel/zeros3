# Physical batching holdout decision

Require the same output pack IDs, output file bytes, output record
counts, and exact reopened retained payloads in every paired lane.
Time the actual repack phase only, not fixture construction or the
post-reopen cross-check. Report CPU and elapsed separately. Do not
promote on this holdout if an arm is over 5% slower in CPU or 8%
slower in elapsed on paired medians and loses at least five of six
pairs on that metric. A clear allocation reduction with stable
timing supports the bookkeeping patch as a memory change.
