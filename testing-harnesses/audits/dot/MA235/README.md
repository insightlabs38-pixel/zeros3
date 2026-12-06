# MA235: Fence older executables before retiring loose snapshot pages

**PROMISING native preview; not selected.** The MA234 test hook
becomes an automatically loaded provider only behind an explicit
experimental format marker. Record the marker after registry and
slabs are durable and before loose copies disappear. Reopen validates
bounded registry and slab directories, exact mappings, contiguous
slab spans and existing page digests on use.

An independent unmodified MA229 executable refuses both read and
write opens after the flag. The new opener refuses a missing
committed registry rather than treating the remaining loose files
as the whole store. Reopen auto-installs the provider. Re-emitting
an existing paged descriptor reuses its verified packed pages and
keeps six loose files; the test also checks it really used paged
publication rather than the flat path.

The native sweep reads all twelve mixed live pages and removes
none. It still only collects loose pages: aligned discard and
retiring packed mappings is a separate operation. 520 objects,
three identical stock/mixed portable snapshots and same-run bundle
bytes, ordinary import, deep verification and 12 concurrent reads
passed in the normal and race panels.

Preview validates needed fencing order but is not an operational
format or deployment. No live store marker changed. See
[REPRODUCE.md](REPRODUCE.md). Next test exact packed reclamation
and re-admission without resurrecting stale physical mappings.
