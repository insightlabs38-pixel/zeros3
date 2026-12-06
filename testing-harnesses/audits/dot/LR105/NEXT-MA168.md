# MA168 next: independent binary multipart recipe records

Prototype a reader/writer in scratch using dense binary refs plus an exact
size-gated dictionary for repeated digests inside one part record. Preserve
the native J2 group boundary, authenticated complete ref list, marker/proof
semantics, old inline or paged reproduction, and the old writer by default.
If trialing actual persisted bytes, use a distinct format fence and existing
experimental opt-in scope; old binaries must refuse it visibly. Include
signed/replayed stores and actual allocated byte comparisons. No new
default or cross-group recipe dependency.
