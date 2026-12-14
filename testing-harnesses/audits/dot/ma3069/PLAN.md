# MA3069 · Separate LIST's pinned namespace capture from its first page read

Stock constructs the first namespace iterator (cache lookup, page read on
miss, validation and initial seek) inside Store.mu. Capture the generation
reference and copy-on-write overlays under the existing lock; construct the
same iterator after releasing the lock. Restrict dispatch to LIST, leaving
other snapshot consumers and all persisted bytes unchanged.

Prove a real namespace write and consolidation can occur after the capture
without mixing old/new keys. Compare exact signed continuation and error
responses plus page-read counts; separately measure locked time in warm and
uncached-page lanes, not infer external writer latency from one endpoint.
Use raced lifecycle checks and only promote after repeatable native evidence.
