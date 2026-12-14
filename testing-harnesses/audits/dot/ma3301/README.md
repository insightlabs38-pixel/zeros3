# MA3301: Standalone online multipart epoch filter

[Patch](sealed-df9798-empty-online-upload-roots.patch) for DF97/98
close `0fdbf475832f35958a30492e6ac991f73e5df0e1`, original
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`.
Do not stack stamps. The
[inverse](reverse-df9798-empty-online-upload-roots.patch)
restores original bytes.

Only omit session clones with no committed parts from online
T0 capture. A zero-byte part still counts. The signed cut kept
an older aborted part in the frozen epoch, picked up a first part
through journal replay, and pinned a reused physical chunk after
the journal cutoff without incorrectly adding it to the frozen
mark. Both signed ETags and all 34 remaining sessions survived
reopen. Ordinary session stats and LIST are not filtered.

Eight focused groups normal/race include graph/full equivalence,
memo/full equivalence, transient and concurrent writers, physical
collection, tier safety, and producer identity. Both Linux builds
passed. Stamped engine: `9de37c136f6dc19990bc72910ab6042ded0c91d3`.
[MA3299](../ma3299/README.md) prices lock-scope capture separately.
