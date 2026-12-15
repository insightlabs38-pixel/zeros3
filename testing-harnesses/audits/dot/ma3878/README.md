# MA3878: one context extent shares across bases, but can thrash

Three measured shapes across four real native CAR bodies (v1/v2
shared payload identities and disjoint payloads) produced exact
ordinary/race bytes and identical fetch/retained-capacity receipts.
Only verified source data and its digest persist; declared length
still checks and the source keeps ordinary locator acquisition.

| Shape | No cross-call reuse fetched | Per-base last fetched / retained | Context-wide last fetched / retained |
|---|---:|---:|---:|
| Clustered | 2,875,730 B | 89,740 / 89,744 B | 44,870 / 14,443 B |
| Alternating shared | 3,894,784 B | 60,856 / 60,858 B | 30,428 / 30,429 B |
| Alternating disjoint | 2,871,680 B | 44,870 / 44,872 B | 2,871,680 / 14,443 B |

One shared slot halves fetch when bodies share a verified block, but
thrashes completely across two disjoint backing chunks in this
trace. Do not enable it generally. MA3898 tests two recency slots
within the same aggregate 256 KiB cap and exposes three-way churn.
Numbers are logical source bytes and retained slice capacities,
not signed traffic timing or physical reads.
