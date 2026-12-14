# MA3310: Combined standalone online epoch capture on DF99/100

The [patch](sealed-df99100-bounded-online-epoch.patch) and
[inverse](reverse-df99100-bounded-online-epoch.patch) apply to
`5e63f63e392cd29ea519ed6fa4024cfd0423af98`, exact owner engine
`be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`.
This is one independent producer stamp. Do not stack it with
MA3301 or other stamped alternatives.

At online T0, only multipart sessions with a committed part
are copied. A zero-byte part still has its root. Capture the
immutable packState and publish the pin epoch before releasing
either writer lock. The maintainer alone builds the roster from
the captured state before returning. This changes neither the
stores' visible sessions nor what the epoch may reclaim.

Eight groups passed normally and under race: signed late part,
aborted earlier root, existing data reused after the journal cut,
zero-byte part and reopen; memo and graph equivalence, transient
roots, concurrent writes, collection, tier safety and producer.
Both Linux builds and exact inverse passed.
Stamped engine: `e9fe9ff566d77909c80efc0250053ad73889895c`.

[MA3299](../ma3299/README.md) prices empty-session capture.
[MA3305](../ma3305/README.md) demonstrates a genuine signed writer
crossing the roster boundary and the separate large-roster lock
mechanism. Those lab timings are not end-to-end results for
this combined version.
