# MA3306: DF99/100 integrated source, read-only attestation

Upstream closed at `5e63f63e392cd29ea519ed6fa4024cfd0423af98`,
tree `86dc4a704d272803cee0a0f01047c47faf86df28`,
engine blob `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`.
[DF99](https://github.com/insightlabs38-pixel/zeros3/blob/5e63f63e392cd29ea519ed6fa4024cfd0423af98/testing-harnesses/deep-frontier/DF99/README.md)
and [DF100](https://github.com/insightlabs38-pixel/zeros3/blob/5e63f63e392cd29ea519ed6fa4024cfd0423af98/testing-harnesses/deep-frontier/DF100/README.md)
are the owner's baselines, not Dot patches.

[Root manifest](owner-root.json) attested all 369 Go/module blobs.
It reused 365 exact old inputs and fetched only four. Nine normal
and race groups passed, including authority transfer/partial reply
handling, lookahead, mixed partition, paged publication, prune,
same-server restore witness and producer identity. Linux amd64
and arm64 built. No full fast-lane rerun is claimed.

[Scope check](raw/source-scopes.txt) found unchanged exact CDC,
serial ingest, reachability, epoch capture, Verify and remote
prefetch functions. Snapshot encode and replication planning did
change, so their old timings do not transfer. Old producer stamps
are not reused. All publication stayed on audit/dot.
