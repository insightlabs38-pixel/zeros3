# LR1188: signed paced response controls

Take exact wide signed v3 batch bytes through the real pinned handler.
Apply one test-only metered response writer at 100 and 1,000 Mbit/s.
Use two known-length raw controls, raw-unknown-length, and gzip-fastest
with the real Go client's transparent decompression. Track actual wire
payload bytes and declared-client response shape. A warmed compressor
and one common capture stage separate response framing/codec from
handler timing differences. Require exact decoded signed replies on
all arms and record receiver-side buffer/whole-request memory behavior.

This is paced loopback, not WAN, and writer simulation includes no loss
or RTT. Do not change production Content-Encoding or authentication.
Report the exact gateway shape and potential expense for fast peers.
