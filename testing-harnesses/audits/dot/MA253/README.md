# MA253 complete: open snapshot handles do not prove catalog coherence

**Native counterexample; no selected runtime change.** Capture and retain open descriptors under the snapshot catalog read lock, release it, capture immutable mutable-root views, then re-open the catalog metadata to compare names, inode identity, length and modification time. Holding an old descriptor pins that file, not an entire set of hidden membership transitions.

The controls worked: same-name replacement was rejected, already pinned old bytes decoded exactly after unlink, reopened bytes matched the new manifest ID, and a four-file policy refused five without returning handles. No nested snapshot and namespace locks were introduced in the lab.

The main counterexample is a normal publish/drop cycle. A second snapshot exists only between the scans. A mutable object exists as current only during that interval. Both endpoint catalog identities compare equal, yet their captured catalog and the mutable-root view did not coexist. Thus before/after descriptor identity is insufficient for cross-category atomicity. A generation covering every visible catalog mutation, or a proven joint capture with bounded resource policy, is needed. Do not interpret MA251's narrower mutable-root improvement as a full catalog solution.
