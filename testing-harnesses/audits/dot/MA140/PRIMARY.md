# MA140 primary: real adaptive online repack

78 actual maintenance passes used their normal plan, pack publication and retirement paths. 24 MiB per seed in signed test storage, one sealed raw pack, with 356 copied SQLite records / 308 Go records; retained source object and all mixed-load PUTs reopened and verified after maintenance, followed by deep store verification. Each condition reproduced exact retained pack IDs, replacement counts, source retirements and bytes.

| Corpus / adaptive shape | Existing → row16 p99 | Paired foreground p99 ratio | Paired maintenance ratio | Paired first replacement record ratio |
|---|---:|---:|---:|---:|
| SQLite steady | 47.79 → 12.02 ms | .267× | 1.050× | .363× |
| SQLite mixed | 104.24 → 10.77 ms | .092× | .838× | .391× |
| SQLite mixed, 55% duty target | 28.84 → 11.52 ms | .397× | 1.091× | .358× |
| Go executable mixed | 55.26 → 16.60 ms | .301× | 1.061× | .363× |

SQLite mixed baseline had large individual wall-time outliers; none of these figures establishes production tail bounds. The robust internal metric is first replacement record, which moves to roughly 36–39% of its paired time across all adaptive pressure scenarios. Both idle adaptive baselines had paired maintenance ≤1.00× for row16. In the unpaced lane, loopback timing swung substantially even with unchanged staging geometry; a separate matched, pinned control acquisition is needed.

The byte ceiling changes preparation geometry only when a 16-record span crosses 2 MiB. It is separately validated with the 192 KiB control, but did not demonstrate a repeatable improvement over the row count for the actual maintenance corpus.
