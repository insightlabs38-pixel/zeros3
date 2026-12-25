# DF181 ideas beyond this assignment

1. **Compressed chunks by what they resemble.** A next state costs 2.4 MB as a gzip archive against its base and 9.6 MB as chunks. Small changed files could travel as edits of the version before,
   as manifests do now; the receiver has both digests to prove the result.
2. **A witness the replica cannot invent.** A check by a hash keyed with the client's random value, answered by source and replica alike, would show that both hold the bytes now, without sending them.
   It needs both servers to read everything.
3. **Retention that knows its replicas.** A source could refuse to prune what a named replica has not confirmed. That is a durable claim of one server on another's space, so it needs an expiry and an owner.
