# Ideas beyond DF179

- **Reading a capture from a running server.** A view that fetches chunks by digest, opened as bundles are (`openBundles`), would let `restore` and `mount` work on a remote capture without an
  archive or a copy first. It needs prefetch in reading order to be fast over a long link.
- **Two stores, one instant.** Each server could freeze its layers on the first message and give the result up on the second if another server failed. The pause then is a round trip, and a
  coordinator that dies between the two needs a rule. Only worth it once an application spans stores.
- **Retention that respects captures.** `tree retain` and `volume retain` could skip generations that a record names. Members would then no longer be independent, so it is the operator's decision.
