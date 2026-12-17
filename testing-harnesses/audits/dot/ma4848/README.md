# MA4848: qualified bounded signed writer plus verified paged replay
One clean producer stamp on pristine DF123/124. This patch is a
standalone **replacement** for MA4828's bounded writer, never a second
forward patch above it. MA4832's bounded hash skips making the frame
and is a competing idea, not composable with this path. MA4846's
catalog scratch is independent.

Only a wide, canonical page-generated frame whose portable hash already
matched may lend the row bytes. Bounded writes and exact Content-Length
avoid a JSON row prepass/re-encode and let the current client skip its
concat copy. Small responses and existing portable APIs are unchanged.
Valid, deliberately noncanonical legacy input retained exact stored
portable bytes and still got bounded typed re-encoding on signed show.

Eight groups each normal/race, including actual signed HTTP/2 after an
early client close and identical 2,048,194-byte bodies on both layouts,
plus existing restore/session/witness cases. Wide legacy kept an unknown
length; wide paged declared the exact byte count. Three focused
retire-all groups and Linux amd64/arm64 passed. Exact forward reconstruction,
inverse and build receipts verified. No upstream merge.

[Independent 12,017-path HTTP/2 holdout](../ma4842/RESULT.md) supplies
the 18–31% median process CPU result; this clean gate shows correctness
and portability, not new remote latency or whole-store speed.
