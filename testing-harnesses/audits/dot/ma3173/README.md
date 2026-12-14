# MA3173 · Retained-version point reads release the mutation lock

In a genuine signed lookup backed by 96 archived versions, both paths
answered the exact historical descriptor, and retained normal missing
version/bucket responses. At the same persisted-read barrier the old
path held Store.mu. The candidate pinned the generation and released the
lock; a same-key PUT and a real namespace consolidation finished before
the retained reader resumed. The reader still served the identical
historical descriptor. Eight focused and eight race groups passed.

This is a controlled stall and namespace cut proof, not a throughput
measurement. The candidate keeps the full original row decoder, verifies
the selected manifest normally, and holds its generation across the read.
No authorization, wire format, publication, or error-message change.
