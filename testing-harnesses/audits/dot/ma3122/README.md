# MA3122 · Checked archived-version point lookup on DF95/96-close

Requalified the DF94 MA3116 change on exact integration
`e2a62797afa73f77d7e1a758e43c86e015f99e00`. Complete history records
are validated while only the requested version is constructed.
There is no format, lock, or index change. Use this standalone patch
on DF95/96-close instead of the older stamped patch.

Both normal and race passed 29 groups each: 240 exact persisted
lookups, three restored objects after reopen, five signed historical
descriptors and the signed missing-version response. DF95 search and
DF96 background/program tests were also selected. Both Linux builds
and exact reapply passed. Engine
`c22423de80a57f46deb6d294366985357289d64d`.

The earlier 10× timing is a warm DF94 lookup result, not an end-to-end
DF95/96 benchmark.
