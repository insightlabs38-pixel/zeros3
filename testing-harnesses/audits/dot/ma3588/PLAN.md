# Detach only emitted multipart delimiter prefixes
Previous MA2443 removed per-member concatenation by slicing
the original immutable key. Price a more conservative current
variant on clean MA3558: slice transiently, clone only the
prefix emitted to the page, so memory referenced by the
response does not grow to include full keys after abort.
Compare two stock arms, raw substring and emitted-only clone
on dense, mostly unique, Unicode/long, no delimiter and late
signed controls. No query changes and no index/write overhead.
