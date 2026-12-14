# MA3220: Durable mutations against bounded flat roster

Test-only instrumentation uses the MA3216 bounded overlay on flat
signed multipart listing for the overlay's named bucket. Attach edits
only after successful local create/abort/complete append, under the
existing publication lock; part replacement and other bucket updates
cannot evict it. Exercise actual signed membership, compound cursors,
forced cap overflow, fallback on grouped/prefixed queries, and reopen.
The authoritative journal is unchanged. Shared-reader or hot-refresh
mutation coverage must be proved separately before production use.
