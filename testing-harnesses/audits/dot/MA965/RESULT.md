# MA965: qualify the ZIP prefill start independently

Pristine DF64. When a native parallel ZIP range starts inside the first STORED segment and that entry is at least 256 KiB, prefill begins at the first requested byte rather than the start of that entry. The candidate does not change the terminal limit, DEFLATE replay, batch budget, validation or write order.

Two independent curl/nginx release-derived ZIP fixtures returned exact bytes for 32 signed native ranges and two whole native replays. Scoped race, DF64 descriptor, producer identity, exact zero-fuzz reapplication, and standalone Linux amd64/arm64 builds passed. Patch SHA-256: 650e5cc420d3fb5be7c4e44a07d080ad76d552edc36efb2458c074f6750b316e.

The actual pack-read evidence comes from MA956 with MA949 in both test arms. The wide front crossing went from 98 to five file reads; the unchanged DEFLATE control did not. This qualifier does not claim an additive speedup, network latency, or cold-device read reduction.
