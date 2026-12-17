# MA4770: reuse a stable replay-safe payload digest, not a signature

Test-only DF123/124 derivative. Bytes are immutable for a call and
its transport-owned attempts. Cache only the payload digest after
first valid request construction; rebuild the request, time and
signature each time. Compare no fault/one 503, empty/64 KiB/8 MiB,
buffered and streamed modes, two stock controls, low artificial retry
delay and local RoundTripper only. Verify exact body framing, digest,
attempt counts, both reply paths and transport close ownership.
Wall time is local instrumentation, not WAN behavior.
