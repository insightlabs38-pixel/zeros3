# MA3307: DF100 shared page checks and writer scheduling

On the exact DF99/100 tree, independently price:
1. Bounded exact comparison of an existing page with a borrowed
   read buffer instead of reading it into a new variable-size
   allocation. Read the whole limited stream, even after a byte
   differs, to preserve read error precedence and the corrupt-page
   verdict. A new file still uses the existing durable writer.
2. A fixed bounded writer group rather than launching a goroutine
   for every emitted page. Preserve the eight-job bound, errors,
   fsync, tree completion and snapshot descriptor visibility.

Verify warm unchanged and clustered updates, actual shared page
content and stored descriptors, same/short/long/damaged files,
and concurrent crash-cut recovery with a thread-safe cut counter.
Measure multiple independent arms at small and larger counts;
never accept preexisting file metadata in place of exact bytes.
