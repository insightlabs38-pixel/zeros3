# MA4350: avoid duplicate native commit envelope allocation
Planning serializes a control body to check its wire cap, then the
caller serializes it again to send. Compare counting encoder
(trailing newline excluded; no retained body) and immutable
exact byte reuse capped at 64 KiB (one pre-serialized envelope per
active window). Same wire cap/response validation, signer,
authorization, chunk negotiation, destination guards and body.
Measure local serialization separately from signed exact commit
and readback. Include near-cap counting checks and large window
fallback; do not claim lower peak heap for retained bytes.
