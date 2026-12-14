# MA2927 · Close grouped authority handles deterministically

Select independently on closed DF91. Store.Close now shuts down
its own grouped log file handles after the work queue drains.
It serializes with authority publication, prevents that closed
index from reloading, and does not affect a distinct live peer.
No on-disk bytes, grouping policy or format changed.

[MA2925](../ma2925/README.md) observed stock leaving 256, 512
and 768 handles after three explicit closes of retained Stores.
The clean patch kept the count at zero after each close, preserved
another reader's handles, and served 88 exact signed responses
in each normal and race run. Concurrent close/read and fresh
independent reopen checks passed along with the focused
cross-process/lifecycle groups, producer identity, and both Linux builds.

Apply the standalone patch to original DF91, not another source
stamp. Reproduce with `bash ma2927/run.sh`; see `raw/byte-proof.txt`.
