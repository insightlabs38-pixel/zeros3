# MA3309: Standalone exact shared-page scratch comparison

[Patch](sealed-df99100-borrowed-snapshot-page-buffer.patch) and
[inverse](reverse-df99100-borrowed-snapshot-page-buffer.patch) apply
to integrated DF99/100 `5e63f63e392cd29ea519ed6fa4024cfd0423af98`,
engine `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`.
Do not stack producer stamps.

Existing page files are still read and compared byte for byte
through the same bound. The helper reads to the bound/EOF even
after mismatch, preserving ordinary I/O error precedence.
Cold file writes, writer pool behavior, fsync and descriptor
publication remain the same. No identity is inferred from the name.

Seven groups passed ordinary/race, including exact short/long/damaged
classification, the thread-safe abrupt writer cut, portable
descriptor, stored memo, restore witness and producer identity.
Both Linux architectures built; inverse restores the owner blob.
Stamped engine: `0a65850431a759f4109e97d92bf121be8bb4de73`.

[MA3307](../ma3307/README.md) measured 3.18→1.89 MB allocated at
16,000 entries with shared pages. The fixed-worker trial is not
included, and there is no dependable speedup claim.
