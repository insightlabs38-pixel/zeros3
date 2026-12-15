# MA3612: clean bounded multipart snapshot XML emission
Compose current MA3558 paging with MA3600 direct snapshot
emitters and bounded initial capacity only. The response
still writes once after all fallible planning. Formats,
ordering, escaping and markers unchanged. The existing
schema encoders remain independent byte oracles.

Nine ordinary and eight race groups, 30 signed direct
encoding/xml comparisons per lane, exact producer and
both Linux builds, exact forward/inverse. UTF, quotes,
empty schema and marker/reopen/overwritten part validated.
MA3600 provides repeated loopback allocations and timing.
This is an alternative to MA3558 and shares that base with
the separate detached-emitted-prefix MA3592 patch.
