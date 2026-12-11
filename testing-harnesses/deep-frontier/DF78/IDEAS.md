# DF78 ideas

| Id | Idea | Rationale | Next step |
|---|---|---|---|
| D78-R | Restart-surviving prefix digest for concurrent uploads | The in-memory prefix (mpPrefix) makes completion O(seams) only in the process that saw the parts; after a restart the next part commit re-hashes from part 1 in the background, but a completion that arrives first hashes every part at the SHA-256 chain rate (≈1 GB/s here, minutes for TB objects). A SHA-256 state holds unhashed tail bytes (it is content, not a digest), so it cannot go into the journal as evidence; a sidecar of states bound to the exact part records it covers, fenced like part pages, could survive restarts. | Only if restart-then-complete of very large uploads is a real pattern: measure open-upload lifetimes first; reuse the part-page integrity and bounds rules rather than a new journal record. |
