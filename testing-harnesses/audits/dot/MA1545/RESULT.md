# MA1545: reuse stable request roots; format Range directly

**Qualified small allocation patch**, not a network-speed result.
Apply `remote-request-shape-df7172.patch` to DF71/72
`7f46a23d99a45afe261c205eeb7067023cfeaf32`, blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`. No changes to
signing, credential lifetime, key construction semantics, range
validation, network policy, or format.

Derive the URL and key prefixes once per immutable remote client.
The real RemoteInit endpoint/prefix refresh replaces the client;
the actual signed proxy test verifies four reads from the relocated
endpoint and sees a new namespace after reconfiguration. Format the
same bounded integer Range value without a general formatter.
[MA1544](../MA1544/RESULT.md) measured 73→69 allocations and
about 114 B less per mocked signed request, both 16 and 64 KiB.

Six focused normal and five race tests pass: 64 exact signed ranges
in each mode including endpoint refresh, ordinary single/bundled/
multipart offload, reopen, raw spans, recall/collect and retirement.
Normal producer identity, both Linux builds and zero-fuzz application
passed. Treat this as low-priority housekeeping, not a default or
throughput change.
