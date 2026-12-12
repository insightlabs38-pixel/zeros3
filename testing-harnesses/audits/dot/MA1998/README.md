# MA1998: constant-time remote index recency

Replace the linear LRU position search and slice shift with a
typed recency list under the existing lock. Cache keys remain
stub path plus sidecar digest. It uses the same parsed-byte
charge, same least-recent victim, same duplicate-load winner,
and retains the original one-oversized-entry behavior. The
verified SHA, parser, and partial-read fallback are untouched.

A list entry stores two links in addition to its key and parsed
index pointer; the parsed byte budget does not count data-structure
metadata, as before. Tests using the internal cache reset now call
one helper. [MA1997](../MA1997/) measures warm, valid parsed
index lookup separately from networking. The patch includes
two test files and the standard producer source stamp.
Engine Git blob: `911c52df81327e92926fdcce1ca0d1f22cc43008`.

Eight focused checks and seven race checks passed, plus both Linux
builds. All three patch files applied with zero fuzz and exact bytes.
